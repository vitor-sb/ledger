package domain

import "time"

type UpcomingPaymentsRequest struct {
	From   time.Time // zero = today
	Months int
	After  *PaymentKey // cursor: only payments strictly after this key
	Limit  int         // 0 = default page size
}

type UpcomingPaymentsPage struct {
	Payments []ScheduledPayment
	Next     *PaymentKey // nil = no more pages
}

type MonthTotal struct {
	Month        string // YYYY-MM
	TotalCents   int64
	PaymentCount int
}

type MonthlyForecast struct {
	Period     Period
	TotalCents int64
	Months     []MonthTotal
}

// JSON contract.

type ScheduledPaymentResponse struct {
	ExpenseID         int64  `json:"expense_id"`
	Title             string `json:"title"`
	DueDate           string `json:"due_date"`
	AmountCents       int64  `json:"amount_cents"`
	InstallmentNumber int    `json:"installment_number"`
}

type UpcomingPaymentsResponse struct {
	Items      []ScheduledPaymentResponse `json:"items"`
	NextCursor string                     `json:"next_cursor,omitempty"`
}

type MonthTotalResponse struct {
	Month        string `json:"month"`
	TotalCents   int64  `json:"total_cents"`
	PaymentCount int    `json:"payment_count"`
}

type MonthlyForecastResponse struct {
	From       string               `json:"from"`
	To         string               `json:"to"`
	TotalCents int64                `json:"total_cents"`
	Months     []MonthTotalResponse `json:"months"`
}
