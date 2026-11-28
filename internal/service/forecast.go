package service

import (
	"context"
	"fmt"
	"runtime"
	"slices"
	"time"

	"ledger/internal/domain"
	"ledger/internal/repository"
)

// ForecastService answers "what will I pay and when", without changing anything.
type ForecastService struct {
	repository repository.ExpenseRepositoryInterface
	clock      Clock
	workers    int // goroutines used to expand expenses; 1 = sequential
}

func NewForecastService(repository repository.ExpenseRepositoryInterface, clock Clock) *ForecastService {
	return &ForecastService{repository: repository, clock: clock, workers: runtime.GOMAXPROCS(0)}
}

// UpcomingPayments lists payments in the period, ordered, with keyset pagination.
func (s *ForecastService) UpcomingPayments(ctx context.Context, req domain.UpcomingPaymentsRequest) (domain.UpcomingPaymentsPage, error) {
	limit, err := resolvePageSize(req.Limit)
	if err != nil {
		return domain.UpcomingPaymentsPage{}, err
	}
	_, payments, err := s.paymentsIn(ctx, req.From, req.Months)
	if err != nil {
		return domain.UpcomingPaymentsPage{}, err
	}
	if req.After != nil {
		start, found := slices.BinarySearchFunc(payments, *req.After, func(p domain.ScheduledPayment, target domain.PaymentKey) int {
			return p.Key().Compare(target)
		})
		if found {
			start++
		}
		payments = payments[start:]
	}
	page := domain.UpcomingPaymentsPage{Payments: payments}
	if len(payments) > limit {
		page.Payments = payments[:limit]
		next := payments[limit-1].Key()
		page.Next = &next
	}
	return page, nil
}

// MonthlyForecast totals the payments of each month. Bounded by domain.MaxPeriodMonths, so no pagination.
func (s *ForecastService) MonthlyForecast(ctx context.Context, from time.Time, months int) (domain.MonthlyForecast, error) {
	period, payments, err := s.paymentsIn(ctx, from, months)
	if err != nil {
		return domain.MonthlyForecast{}, err
	}
	forecast := domain.MonthlyForecast{Period: period, Months: []domain.MonthTotal{}}
	// Payments come sorted, so a month change is detected by comparing year and month as
	// ints. Formatting the string for every payment allocated once per payment (the
	// profile showed it); now it is formatted once per month.
	var lastYear int
	var lastMonth time.Month
	for _, p := range payments {
		if year, month, _ := p.DueDate.Date(); len(forecast.Months) == 0 || year != lastYear || month != lastMonth {
			lastYear, lastMonth = year, month
			forecast.Months = append(forecast.Months, domain.MonthTotal{Month: p.DueDate.Format("2006-01")})
		}
		current := &forecast.Months[len(forecast.Months)-1]
		current.TotalCents += p.AmountCents
		current.PaymentCount++
		forecast.TotalCents += p.AmountCents
	}
	return forecast, nil
}

// paymentsIn loads every expense and expands it into the period, sorted by PaymentKey.
// NOTE: all in memory, fine for hundreds or thousands of expenses; push the expansion
// into SQL (generate_series) or cache if the volume grows.
func (s *ForecastService) paymentsIn(ctx context.Context, from time.Time, months int) (domain.Period, []domain.ScheduledPayment, error) {
	if from.IsZero() {
		from = s.clock()
	}
	period, err := domain.NewPeriod(from, months)
	if err != nil {
		return domain.Period{}, nil, err
	}
	expenses, err := s.repository.ListAll(ctx)
	if err != nil {
		return domain.Period{}, nil, fmt.Errorf("list expenses: %w", err)
	}
	payments, err := expandPayments(ctx, expenses, period, s.workers)
	if err != nil {
		return domain.Period{}, nil, fmt.Errorf("expand payments: %w", err)
	}
	return period, payments, nil
}
