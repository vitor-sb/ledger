package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"ledger/internal/domain"
	"ledger/internal/repository"
	"ledger/internal/service"
)

// fakeRepository lets the tests go through the real services. Each field forces the
// outcome of one repository call; the embedded interface covers the rest.
type fakeRepository struct {
	repository.ExpenseRepositoryInterface
	findErr    error
	cancelled  bool // FindByID returns an already cancelled expense
	listAllErr error
	expenses   []domain.Expense
}

func monthlyRent(id int64) domain.Expense {
	return domain.Expense{
		ID: id, Title: "Rent", AmountCents: 100,
		FirstDueDate: time.Date(2026, 11, 5, 0, 0, 0, 0, time.UTC), Recurrence: domain.RecurrenceMonthly,
	}
}

func (f fakeRepository) Create(context.Context, domain.Expense) (int64, error) { return 7, nil }

func (f fakeRepository) FindByID(_ context.Context, id int64) (domain.Expense, error) {
	expense := monthlyRent(id)
	if f.cancelled {
		expense.CancelledFrom = &expense.FirstDueDate
	}
	return expense, f.findErr
}

// ListAfter returns `limit` expenses, so there is always a next page.
func (f fakeRepository) ListAfter(_ context.Context, afterID int64, limit int) ([]domain.Expense, error) {
	var expenses []domain.Expense
	for i := range limit {
		expenses = append(expenses, monthlyRent(afterID+int64(i)+1))
	}
	return expenses, nil
}

func (f fakeRepository) ListAll(context.Context) ([]domain.Expense, error) {
	return f.expenses, f.listAllErr
}

func (f fakeRepository) RecordCancellation(context.Context, int64, time.Time) error { return nil }

func (f fakeRepository) RecordSkippedInstallment(context.Context, int64, int) error { return nil }

func newTestRouter(fake fakeRepository) http.Handler {
	clock := func() time.Time { return time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC) }
	return NewRouter(
		NewExpenseHandler(service.NewExpenseService(fake, clock)),
		NewForecastHandler(service.NewForecastService(fake, clock)),
	)
}

func call(h http.Handler, method, url, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, url, strings.NewReader(body)))
	return rec
}

func TestEndpoints(t *testing.T) {
	healthy := newTestRouter(fakeRepository{expenses: []domain.Expense{monthlyRent(1)}})
	validExpense := `{"title":"Rent","amount_cents":100,"first_due_date":"2026-11-05","recurrence":"MENSAL"}`
	tests := []struct {
		name         string
		handler      http.Handler
		method, url  string
		body         string
		wantStatus   int
		wantContains string
	}{
		{"register ok", healthy, "POST", "/expenses", validExpense, 201, `"id":7`},
		{"register: domain validation is 422", healthy, "POST", "/expenses", `{"title":"","amount_cents":100,"first_due_date":"2026-11-05","recurrence":"MENSAL"}`, 422, "title"},
		{"register: unknown field is 400", healthy, "POST", "/expenses", `{"title":"x","bogus":1}`, 400, "malformed"},
		{"register: bad date is 400", healthy, "POST", "/expenses", `{"title":"x","first_due_date":"05/11/2026"}`, 400, "YYYY-MM-DD"},
		{"list returns next_cursor", healthy, "GET", "/expenses?limit=1", "", 200, `"next_cursor"`},
		{"list: invalid cursor is 400", healthy, "GET", "/expenses?after=@@@", "", 400, "invalid cursor"},
		{"cancel with empty body", healthy, "POST", "/expenses/3/cancellation", "", 201, `"cancelled_from"`},
		{"cancel: bad id is 400", healthy, "POST", "/expenses/abc/cancellation", "", 400, "id"},
		{"cancel: unknown expense is 404", newTestRouter(fakeRepository{findErr: domain.ErrNotFound}), "POST", "/expenses/3/cancellation", "", 404, "not found"},
		{"cancel: already cancelled is 409", newTestRouter(fakeRepository{cancelled: true}), "POST", "/expenses/3/cancellation", "", 409, "conflict"},
		{"skip installment", healthy, "POST", "/expenses/3/skipped-installments", `{"installment_number":2}`, 201, `"skipped_installments":[2]`},
		{"upcoming payments with cursor", healthy, "GET", "/upcoming-payments?months=2&limit=1", "", 200, `"next_cursor"`},
		{"upcoming payments: bad cursor", healthy, "GET", "/upcoming-payments?after=Zm9v", "", 400, "invalid cursor"},
		{"monthly forecast", healthy, "GET", "/monthly-forecast?from=2026-11-01&months=1", "", 200, `"total_cents":100`},
		{"months not an integer", healthy, "GET", "/monthly-forecast?months=abc", "", 400, "integer"},
		{"serves the OpenAPI spec", healthy, "GET", "/openapi.yaml", "", 200, "openapi: 3.0.3"},
		{"unexpected error hides details", newTestRouter(fakeRepository{listAllErr: errors.New("pg: password=secret")}), "GET", "/monthly-forecast", "", 500, "internal error"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := call(tc.handler, tc.method, tc.url, tc.body)
			if rec.Code != tc.wantStatus || !strings.Contains(rec.Body.String(), tc.wantContains) {
				t.Errorf("got %d %q; want %d containing %q", rec.Code, rec.Body, tc.wantStatus, tc.wantContains)
			}
			if strings.Contains(rec.Body.String(), "secret") {
				t.Error("internal error leaked to the client")
			}
		})
	}
}

func TestCursorsRoundTrip(t *testing.T) {
	if id, err := decodeExpenseCursor(encodeExpenseCursor(42)); err != nil || id != 42 {
		t.Errorf("expense cursor = %d, %v", id, err)
	}
	key := domain.PaymentKey{DueDate: time.Date(2026, 11, 5, 0, 0, 0, 0, time.UTC), ExpenseID: 9, InstallmentNumber: 3}
	got, err := decodePaymentCursor(encodePaymentCursor(key))
	if err != nil || got == nil || got.Compare(key) != 0 {
		t.Errorf("payment cursor = %+v, %v", got, err)
	}
}
