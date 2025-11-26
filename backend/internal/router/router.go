package router

import (
	"family-accounting/internal/controller"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func NewRouter(trxCtrl controller.TransactionsControllerProvider, savingsCtrl controller.TotalSavingsControllerProvider, authController controller.AuthControllerProvider) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(120 * time.Second))
	r.Use(corsMiddleware)
	r.Route("/api", func(r chi.Router) {
		// Public routes
		r.Group(func(r chi.Router) {
			r.Route("/auth", func(r chi.Router) {
				r.Post("/login", authController.Login)
			})
		})
		// Protected routes
		r.Group(func(r chi.Router) {
			r.Use(authController.AuthMiddleware)
			r.Route("/transactions", func(r chi.Router) {
				r.Get("/", trxCtrl.GetTransactions)
				r.Post("/", trxCtrl.CreateTransaction)
				r.Put("/", trxCtrl.UpdateTransaction)
				r.Delete("/", trxCtrl.DeleteTransaction)
			})
			r.Route("/total-savings", func(r chi.Router) {
				r.Get("/", savingsCtrl.GetTotalSavings)
			})
		})
	})

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"healthy"}`))
	})

	return r
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
