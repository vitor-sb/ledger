package domain

import "time"

// DateLayout is how dates travel in the API.
const DateLayout = "2006-01-02"

// RegisterExpenseInput is an already parsed registration, as the service receives it.
type RegisterExpenseInput struct {
	Title            string
	AmountCents      int64
	FirstDueDate     time.Time
	Recurrence       Recurrence
	InstallmentCount int
}

type ExpensePage struct {
	Expenses    []Expense
	NextAfterID int64 // 0 = no more pages; otherwise pass it back as afterID
}

// JSON contract, kept apart from the Expense entity.

type RegisterExpenseRequest struct {
	Title            string `json:"title"`
	AmountCents      int64  `json:"amount_cents"`
	FirstDueDate     string `json:"first_due_date"`
	Recurrence       string `json:"recurrence"`
	InstallmentCount int    `json:"installment_count"`
}

type CancelExpenseRequest struct {
	EffectiveDate string `json:"effective_date"` // optional, default today
}

type SkipInstallmentRequest struct {
	InstallmentNumber int `json:"installment_number"`
}

type ExpenseResponse struct {
	ID                  int64   `json:"id"`
	Title               string  `json:"title"`
	AmountCents         int64   `json:"amount_cents"`
	FirstDueDate        string  `json:"first_due_date"`
	Recurrence          string  `json:"recurrence"`
	InstallmentCount    int     `json:"installment_count,omitempty"`
	CancelledFrom       *string `json:"cancelled_from,omitempty"`
	SkippedInstallments []int   `json:"skipped_installments,omitempty"`
}

type ExpensePageResponse struct {
	Items      []ExpenseResponse `json:"items"`
	NextCursor string            `json:"next_cursor,omitempty"`
}

func NewExpenseResponse(e Expense) ExpenseResponse {
	response := ExpenseResponse{
		ID: e.ID, Title: e.Title, AmountCents: e.AmountCents, FirstDueDate: e.FirstDueDate.Format(DateLayout),
		Recurrence: string(e.Recurrence), InstallmentCount: e.InstallmentCount, SkippedInstallments: e.SkippedInstallments,
	}
	if e.CancelledFrom != nil {
		formatted := e.CancelledFrom.Format(DateLayout)
		response.CancelledFrom = &formatted
	}
	return response
}
