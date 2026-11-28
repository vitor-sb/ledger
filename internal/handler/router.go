// Package handler translates HTTP/JSON into calls to the services. No business rules here.
package handler

import (
	_ "embed"
	"net/http"

	"ledger/internal/middleware"
)

//go:embed openapi.yaml
var openAPISpec []byte

// NewRouter registers every route and wraps them with the middlewares.
func NewRouter(expenses *ExpenseHandler, forecasts *ForecastHandler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /expenses", expenses.Register)
	mux.HandleFunc("GET /expenses", expenses.List)
	mux.HandleFunc("POST /expenses/{id}/cancellation", expenses.Cancel)
	mux.HandleFunc("POST /expenses/{id}/skipped-installments", expenses.SkipInstallment)
	mux.HandleFunc("GET /upcoming-payments", forecasts.UpcomingPayments)
	mux.HandleFunc("GET /monthly-forecast", forecasts.MonthlyForecast)
	mux.HandleFunc("GET /openapi.yaml", serveOpenAPISpec)
	return middleware.RecoverFromPanics(middleware.LogRequests(mux))
}

func serveOpenAPISpec(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/yaml")
	_, _ = w.Write(openAPISpec)
}
