package repository

import (
	"context"
	"errors"
	"family-accounting/internal/models"
	"family-accounting/internal/utils"
	"fmt"
	"google.golang.org/api/option"
	"google.golang.org/api/sheets/v4"
	"os"
)

type GoogleSheetsRepository struct {
	credentialsPath     string
	spreadsheetId       string
	transactionsSheetId int64
	service             *sheets.Service
}

type GoogleSheetsRepositoryProvider interface {
	GetTotalSavings(*context.Context) (*models.TotalSavings, error)

	GetTransactions(*context.Context) ([]*models.Transaction, error)
	GetTransactionById(*context.Context, string) (*models.Transaction, int64, error)
	UpdateTransaction(*context.Context, *models.Transaction) (*models.Transaction, error)
	CreateTransaction(*context.Context, *models.Transaction) (*models.Transaction, error)
	DeleteTransaction(*context.Context, string) error
}

func New(credentialsPath string, spreadsheetId string, transactionsSheetId int64) (*GoogleSheetsRepository, error) {
	ctx := context.Background()
	credentialsJson, err := os.ReadFile(credentialsPath)
	if err != nil {
		return nil, err
	}
	opts := option.WithCredentialsJSON(credentialsJson)
	service, err := sheets.NewService(ctx, opts)
	if err != nil {
		return nil, err
	}
	return &GoogleSheetsRepository{
		credentialsPath,
		spreadsheetId,
		transactionsSheetId,
		service,
	}, nil
}

func (r *GoogleSheetsRepository) GetTotalSavings(ctx *context.Context) (*models.TotalSavings, error) {
	totalSavingsCurrencyMap := []string{
		"USD",
		"RUB",
		"EUR",
		"GEL",
		"AED",
		"BTC",
		"USDT",
	}
	res, err := r.service.Spreadsheets.Values.Get(r.spreadsheetId, "B2:I3").Context(*ctx).Do()
	if err != nil {
		return nil, err
	}
	totalSavings := models.TotalSavings{
		TotalUsd:   utils.NewCellValue(res.Values[1][7]).FloatOrDefault(0),
		Currencies: make([]*models.CurrencySum, 6),
	}
	for i := range 6 {
		totalSavings.Currencies[i] = &models.CurrencySum{
			Currency: totalSavingsCurrencyMap[i],
			Value:    utils.NewCellValue(res.Values[0][i]).FloatOrDefault(0),
			UsdValue: utils.NewCellValue(res.Values[1][i]).FloatOrDefault(0),
		}
	}
	return &totalSavings, nil
}

func (r *GoogleSheetsRepository) GetTransactions(ctx *context.Context) ([]*models.Transaction, error) {
	res, err := r.service.Spreadsheets.Values.Get(r.spreadsheetId, "'Транзакции'!A3:E").Context(*ctx).Do()
	if err != nil {
		return nil, err
	}
	rows := res.Values
	transactions := make([]*models.Transaction, len(rows))
	for i, row := range rows {
		transaction, err := models.NewTransaction(
			utils.NewCellValue(row[4]).String(),
			utils.NewCellValue(row[0]).String(),
			utils.NewCellValue(row[1]).String(),
			utils.NewCellValue(row[2]).FloatOrDefault(0),
			utils.NewCellValue(row[3]).String(),
		)
		if err != nil {
			return nil, err
		}
		transactions[i] = transaction
	}
	return transactions, nil
}

func (r *GoogleSheetsRepository) GetTransactionById(ctx *context.Context, id string) (*models.Transaction, int64, error) {
	transactions, err := r.GetTransactions(ctx)
	if err != nil {
		return nil, -1, err
	}
	for index, transaction := range transactions {
		if transaction.ID == id {
			return transaction, int64(index), nil
		}
	}
	return nil, -1, errors.New("transaction with id " + id + " not found")
}

func (r *GoogleSheetsRepository) UpdateTransaction(ctx *context.Context, transaction *models.Transaction) (*models.Transaction, error) {
	if !transaction.IsValid() {
		return nil, errors.New("invalid transaction")
	}
	_, index, err := r.GetTransactionById(ctx, transaction.ID)
	if err != nil {
		return nil, err
	}
	rangeRow := 3 + index
	rangeStr := fmt.Sprintf("'Транзакции'!A%d:E%d", rangeRow, rangeRow)
	fmt.Println(transaction.ID)
	valueRange := &sheets.ValueRange{
		Values: [][]interface{}{
			{
				transaction.Name,
				transaction.Date,
				transaction.Value,
				transaction.Currency,
				transaction.ID,
			},
		},
	}
	_, err = r.service.Spreadsheets.Values.Update(r.spreadsheetId, rangeStr, valueRange).ValueInputOption("RAW").Context(*ctx).Do()
	if err != nil {
		return nil, err
	}
	return transaction, nil
}

func (r *GoogleSheetsRepository) CreateTransaction(ctx *context.Context, transaction *models.Transaction) (*models.Transaction, error) {
	if !transaction.IsValid() {
		return nil, errors.New("invalid transaction")
	}
	rows, err := r.GetTransactions(ctx)
	if err != nil {
		return nil, err
	}
	insertIndex := int64(len(rows) + 2)
	requests := []*sheets.Request{
		{
			CopyPaste: &sheets.CopyPasteRequest{
				Source: &sheets.GridRange{
					SheetId:          r.transactionsSheetId,
					StartRowIndex:    1,
					EndRowIndex:      2,
					StartColumnIndex: 0,
					// EndColumnIndex not specified = all columns
				},
				Destination: &sheets.GridRange{
					SheetId:          r.transactionsSheetId,
					StartRowIndex:    insertIndex,
					EndRowIndex:      insertIndex + 1,
					StartColumnIndex: 0,
				},
				PasteType: "PASTE_NORMAL", // Copies everything
			},
		},
		{
			UpdateCells: &sheets.UpdateCellsRequest{
				Range: &sheets.GridRange{
					SheetId:          r.transactionsSheetId,
					StartRowIndex:    insertIndex,
					EndRowIndex:      insertIndex + 1,
					StartColumnIndex: 0,
					EndColumnIndex:   5, // Update columns A-E
				},
				Rows: []*sheets.RowData{
					{
						Values: []*sheets.CellData{
							{UserEnteredValue: &sheets.ExtendedValue{StringValue: &transaction.Name}},
							{UserEnteredValue: &sheets.ExtendedValue{StringValue: &transaction.Date}},
							{UserEnteredValue: &sheets.ExtendedValue{NumberValue: &transaction.Value}},
							{UserEnteredValue: &sheets.ExtendedValue{StringValue: &transaction.Currency}},
							{UserEnteredValue: &sheets.ExtendedValue{StringValue: &transaction.ID}},
						},
					},
				},
				Fields: "userEnteredValue",
			},
		},
	}
	batchUpdateRequest := &sheets.BatchUpdateSpreadsheetRequest{
		Requests: requests,
	}
	_, err = r.service.Spreadsheets.BatchUpdate(r.spreadsheetId, batchUpdateRequest).Context(*ctx).Do()
	if err != nil {
		return nil, err
	}

	return transaction, nil
}

func (r *GoogleSheetsRepository) DeleteTransaction(ctx *context.Context, transactionId string) error {
	_, index, err := r.GetTransactionById(ctx, transactionId)
	if err != nil {
		return err
	}
	deleteIndex := index + 2
	requests := []*sheets.Request{
		{
			DeleteDimension: &sheets.DeleteDimensionRequest{
				Range: &sheets.DimensionRange{
					SheetId:    r.transactionsSheetId,
					Dimension:  "ROWS",
					StartIndex: deleteIndex,
					EndIndex:   deleteIndex + 1,
				},
			},
		},
	}
	batchUpdateRequest := &sheets.BatchUpdateSpreadsheetRequest{
		Requests: requests,
	}
	_, err = r.service.Spreadsheets.BatchUpdate(r.spreadsheetId, batchUpdateRequest).Context(*ctx).Do()
	return err
}
