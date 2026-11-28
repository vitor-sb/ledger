package handler

import (
	"net/http"
	"time"

	"ledger/internal/domain"
	"ledger/internal/service"
)

const defaultForecastMonths = 3

type ForecastHandler struct {
	forecastService *service.ForecastService
}

func NewForecastHandler(forecastService *service.ForecastService) *ForecastHandler {
	return &ForecastHandler{forecastService: forecastService}
}

// forecastParams reads the shared ?from=YYYY-MM-DD&months=N parameters.
func forecastParams(w http.ResponseWriter, r *http.Request) (from time.Time, months int, ok bool) {
	query := r.URL.Query()
	if value := query.Get("from"); value != "" {
		if from, ok = parseDate(w, "from", value); !ok {
			return
		}
	}
	months, err := optionalInt(query.Get("months"), defaultForecastMonths)
	if err != nil {
		writeBadRequest(w, "months: must be an integer")
		return from, 0, false
	}
	return from, months, true
}

// GET /upcoming-payments?from=&months=&limit=&after=<cursor>
func (h *ForecastHandler) UpcomingPayments(w http.ResponseWriter, r *http.Request) {
	from, months, ok := forecastParams(w, r)
	if !ok {
		return
	}
	query := r.URL.Query()
	after, err := decodePaymentCursor(query.Get("after"))
	if err != nil {
		writeBadRequest(w, err.Error())
		return
	}
	limit, err := optionalInt(query.Get("limit"), 0)
	if err != nil {
		writeBadRequest(w, "limit: must be an integer")
		return
	}
	page, err := h.forecastService.UpcomingPayments(r.Context(), domain.UpcomingPaymentsRequest{
		From: from, Months: months, After: after, Limit: limit,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	resp := domain.UpcomingPaymentsResponse{Items: make([]domain.ScheduledPaymentResponse, 0, len(page.Payments))}
	for _, p := range page.Payments {
		resp.Items = append(resp.Items, domain.ScheduledPaymentResponse{
			ExpenseID: p.ExpenseID, Title: p.Title, DueDate: p.DueDate.Format(domain.DateLayout),
			AmountCents: p.AmountCents, InstallmentNumber: p.InstallmentNumber,
		})
	}
	if page.Next != nil {
		resp.NextCursor = encodePaymentCursor(*page.Next)
	}
	writeJSON(w, http.StatusOK, resp)
}

// GET /monthly-forecast?from=&months=
func (h *ForecastHandler) MonthlyForecast(w http.ResponseWriter, r *http.Request) {
	from, months, ok := forecastParams(w, r)
	if !ok {
		return
	}
	forecast, err := h.forecastService.MonthlyForecast(r.Context(), from, months)
	if err != nil {
		writeError(w, err)
		return
	}
	resp := domain.MonthlyForecastResponse{
		From: forecast.Period.From.Format(domain.DateLayout), To: forecast.Period.To.Format(domain.DateLayout),
		TotalCents: forecast.TotalCents, Months: make([]domain.MonthTotalResponse, 0, len(forecast.Months)),
	}
	for _, m := range forecast.Months {
		resp.Months = append(resp.Months, domain.MonthTotalResponse{
			Month: m.Month, TotalCents: m.TotalCents, PaymentCount: m.PaymentCount,
		})
	}
	writeJSON(w, http.StatusOK, resp)
}
