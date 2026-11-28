package domain

import "testing"

// BenchmarkScheduledPaymentsIn isolates the per-expense expansion, which is what
// dominates paymentsIn. The daily case is the worst one: it walks every installment
// since the first due date.
func BenchmarkScheduledPaymentsIn(b *testing.B) {
	period, err := NewPeriod(date("2026-11-01"), 12)
	if err != nil {
		b.Fatal(err)
	}
	for _, recurrence := range []Recurrence{RecurrenceDaily, RecurrenceMonthly, RecurrenceOnce} {
		b.Run(string(recurrence), func(b *testing.B) {
			expense := Expense{ID: 1, Title: "bench", AmountCents: 1000, FirstDueDate: date("2024-11-01"), Recurrence: recurrence}
			b.ReportAllocs()
			for b.Loop() {
				_ = expense.ScheduledPaymentsIn(period)
			}
		})
	}
}
