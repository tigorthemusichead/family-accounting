package controller

import (
	"encoding/json"
	"family-accounting/internal/models"
	"family-accounting/internal/service"
	"family-accounting/internal/utils"
	"net/http"
	"time"
)

type TransactionsController struct {
	service service.TransactionsServiceProvider
}

type TransactionsControllerProvider interface {
	GetTransactions(w http.ResponseWriter, r *http.Request)
	CreateTransaction(w http.ResponseWriter, r *http.Request)
	UpdateTransaction(w http.ResponseWriter, r *http.Request)
	DeleteTransaction(w http.ResponseWriter, r *http.Request)
}

func NewTransactionsController(service service.TransactionsServiceProvider) *TransactionsController {
	return &TransactionsController{
		service: service,
	}
}

type GetTransactionsResponse struct {
	Data    []*models.Transaction `json:"data"`
	Time    time.Duration
	Success bool
}

func (c *TransactionsController) GetTransactions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		utils.RespondError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	start := time.Now()
	transactions, err := c.service.GetTransactions(r.Context())
	duration := time.Since(start)

	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "failed to get transactions")
		return
	}

	utils.RespondJSON(w, http.StatusOK, GetTransactionsResponse{
		Time:    duration,
		Data:    transactions,
		Success: true,
	})
}

type CreateTransactionRequest struct {
	Name     string  `json:"name"`
	Date     string  `json:"date"`
	Value    float64 `json:"value"`
	Currency string  `json:"currency"`
}

type CreateTransactionResponse struct {
	Time    time.Duration
	Success bool
}

func (c *TransactionsController) CreateTransaction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		utils.RespondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req CreateTransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	transaction, err := models.NewTransaction(
		"",
		req.Name,
		req.Date,
		req.Value,
		req.Currency,
	)

	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, "transaction is not valid")
	}

	start := time.Now()
	err = c.service.CreateTransaction(r.Context(), transaction)
	duration := time.Since(start)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "failed to create transaction")
		return
	}

	utils.RespondJSON(w, http.StatusOK, CreateTransactionResponse{
		Time:    duration,
		Success: true,
	})
}

type UpdateTransactionRequest struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Date     string  `json:"date"`
	Value    float64 `json:"value"`
	Currency string  `json:"currency"`
}

type UpdateTransactionResponse struct {
	Time    time.Duration
	Success bool
}

func (c *TransactionsController) UpdateTransaction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		utils.RespondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req UpdateTransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	transaction, err := models.NewTransaction(
		req.ID,
		req.Name,
		req.Date,
		req.Value,
		req.Currency,
	)

	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, "transaction is not valid")
	}

	start := time.Now()
	err = c.service.UpdateTransaction(r.Context(), transaction)
	duration := time.Since(start)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "failed to update transaction")
	}
	utils.RespondJSON(w, http.StatusOK, CreateTransactionResponse{
		Time:    duration,
		Success: true,
	})
}

type DeleteTransactionRequest struct {
	ID string `json:"id"`
}

type DeleteTransactionResponse struct {
	Time    time.Duration
	Success bool
}

func (c *TransactionsController) DeleteTransaction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		utils.RespondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req DeleteTransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	start := time.Now()
	err := c.service.DeleteTransaction(r.Context(), req.ID)
	duration := time.Since(start)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "failed to delete transaction")
	}
	utils.RespondJSON(w, http.StatusOK, DeleteTransactionResponse{
		Time:    duration,
		Success: true,
	})
}
