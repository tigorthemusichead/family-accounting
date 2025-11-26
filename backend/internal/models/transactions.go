package models

import (
	"errors"

	"github.com/google/uuid"
)

const (
	CurrencyUSD  = "USD"
	CurrencyEUR  = "EUR"
	CurrencyRUB  = "RUB"
	CurrencyGEL  = "GEL"
	CurrencyAED  = "AED"
	CurrencyBTC  = "BTC"
	CurrencyUSDT = "USDT"
)

var Currencies = []string{
	CurrencyUSD,
	CurrencyEUR,
	CurrencyRUB,
	CurrencyGEL,
	CurrencyAED,
	CurrencyBTC,
	CurrencyUSDT,
}

type TransactionProvider interface {
	isValid() bool
}

type Transaction struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Date     string  `json:"date"`
	Value    float64 `json:"value"`
	Currency string  `json:"currency"`
}

func NewTransaction(id string, name string, date string, value float64, currency string) (*Transaction, error) {
	if id == "" {
		id = uuid.New().String()
	}
	transaction := &Transaction{
		ID:       id,
		Name:     name,
		Date:     date,
		Value:    value,
		Currency: currency,
	}
	if !transaction.IsValid() {
		return nil, errors.New("created transaction is not valid")
	}
	return transaction, nil
}

func (t *Transaction) IsValid() bool {
	currencyValid := false
	for _, currency := range Currencies {
		if t.Currency == currency {
			currencyValid = true
		}
	}
	return currencyValid && t.ID != "" && t.Date != "" && t.Name != ""
}
