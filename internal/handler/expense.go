package handler

import (
	"net/http"
	"strconv"
	"time"

	"ledger/internal/domain"
	"ledger/internal/service"
)

type ExpenseHandler struct {
	expenseService *service.ExpenseService
}

func NewExpenseHandler(expenseService *service.ExpenseService) *ExpenseHandler {
	return &ExpenseHandler{expenseService: expenseService}
}

// POST /expenses
func (h *ExpenseHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req domain.RegisterExpenseRequest
	if !decodeJSONBody(w, r, &req) {
		return
	}
	firstDueDate, ok := parseDate(w, "first_due_date", req.FirstDueDate)
	if !ok {
		return
	}
	expense, err := h.expenseService.Register(r.Context(), domain.RegisterExpenseInput{
		Title: req.Title, AmountCents: req.AmountCents, FirstDueDate: firstDueDate,
		Recurrence: domain.Recurrence(req.Recurrence), InstallmentCount: req.InstallmentCount,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, domain.NewExpenseResponse(expense))
}

// GET /expenses?limit=20&after=<cursor>
func (h *ExpenseHandler) List(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	afterID, err := decodeExpenseCursor(query.Get("after"))
	if err != nil {
		writeBadRequest(w, err.Error())
		return
	}
	limit, err := optionalInt(query.Get("limit"), 0)
	if err != nil {
		writeBadRequest(w, "limit: must be an integer")
		return
	}
	page, err := h.expenseService.List(r.Context(), afterID, limit)
	if err != nil {
		writeError(w, err)
		return
	}
	resp := domain.ExpensePageResponse{Items: make([]domain.ExpenseResponse, 0, len(page.Expenses))}
	for _, e := range page.Expenses {
		resp.Items = append(resp.Items, domain.NewExpenseResponse(e))
	}
	if page.NextAfterID != 0 {
		resp.NextCursor = encodeExpenseCursor(page.NextAfterID)
	}
	writeJSON(w, http.StatusOK, resp)
}

// POST /expenses/{id}/cancellation
func (h *ExpenseHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	expenseID, ok := parseExpenseID(w, r)
	if !ok {
		return
	}
	var req domain.CancelExpenseRequest
	if !decodeOptionalJSONBody(w, r, &req) {
		return
	}
	var effectiveDate time.Time
	if req.EffectiveDate != "" {
		if effectiveDate, ok = parseDate(w, "effective_date", req.EffectiveDate); !ok {
			return
		}
	}
	expense, err := h.expenseService.Cancel(r.Context(), expenseID, effectiveDate)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, domain.NewExpenseResponse(expense))
}

// POST /expenses/{id}/skipped-installments
func (h *ExpenseHandler) SkipInstallment(w http.ResponseWriter, r *http.Request) {
	expenseID, ok := parseExpenseID(w, r)
	if !ok {
		return
	}
	var req domain.SkipInstallmentRequest
	if !decodeJSONBody(w, r, &req) {
		return
	}
	expense, err := h.expenseService.SkipInstallment(r.Context(), expenseID, req.InstallmentNumber)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, domain.NewExpenseResponse(expense))
}

func parseExpenseID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		writeBadRequest(w, "id: must be a positive integer")
		return 0, false
	}
	return id, true
}
