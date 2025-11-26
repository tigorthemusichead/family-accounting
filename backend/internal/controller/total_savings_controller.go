package controller

import (
	"family-accounting/internal/models"
	"family-accounting/internal/service"
	"family-accounting/internal/utils"
	"net/http"
	"time"
)

type TotalSavingsController struct {
	service service.TotalSavingsServiceProvider
}

type TotalSavingsControllerProvider interface {
	GetTotalSavings(w http.ResponseWriter, r *http.Request)
}

func NewTotalSavingsController(service service.TotalSavingsServiceProvider) *TotalSavingsController {
	return &TotalSavingsController{
		service: service,
	}
}

type GetTotalSavingsResponse struct {
	Data    *models.TotalSavings `json:"data"`
	Time    time.Duration        `json:"time"`
	Success bool                 `json:"success"`
}

func (t *TotalSavingsController) GetTotalSavings(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		utils.RespondError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	start := time.Now()
	totalSavings, err := t.service.GetTotalSavings(r.Context())
	duration := time.Since(start)

	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "failed to get transactions")
		return
	}

	utils.RespondJSON(w, http.StatusOK, GetTotalSavingsResponse{
		Data:    totalSavings,
		Time:    duration,
		Success: true,
	})
}
