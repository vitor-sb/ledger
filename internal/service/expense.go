// Package service holds the use cases: it applies the business rules and calls the repository.
package service

import (
	"context"
	"fmt"
	"slices"
	"time"

	"ledger/internal/domain"
	"ledger/internal/repository"
)

// Clock is injected so "today" is controllable in tests.
type Clock func() time.Time

// ExpenseService changes the state of expenses: register, cancel, skip an installment, list.
type ExpenseService struct {
	repository repository.ExpenseRepositoryInterface
	clock      Clock
}

func NewExpenseService(repository repository.ExpenseRepositoryInterface, clock Clock) *ExpenseService {
	return &ExpenseService{repository: repository, clock: clock}
}

func (s *ExpenseService) Register(ctx context.Context, in domain.RegisterExpenseInput) (domain.Expense, error) {
	expense, err := domain.NewExpense(in.Title, in.AmountCents, in.FirstDueDate, in.Recurrence, in.InstallmentCount)
	if err != nil {
		return domain.Expense{}, err
	}
	if expense.ID, err = s.repository.Create(ctx, expense); err != nil {
		return domain.Expense{}, fmt.Errorf("create expense: %w", err)
	}
	return expense, nil
}

// Cancel stops every payment due on or after effectiveDate (zero = today).
// Earlier payments stay in the history.
func (s *ExpenseService) Cancel(ctx context.Context, expenseID int64, effectiveDate time.Time) (domain.Expense, error) {
	expense, err := s.repository.FindByID(ctx, expenseID)
	if err != nil {
		return domain.Expense{}, err
	}
	if expense.CancelledFrom != nil {
		return domain.Expense{}, fmt.Errorf("%w: expense %d is already cancelled", domain.ErrConflict, expenseID)
	}
	if effectiveDate.IsZero() {
		effectiveDate = s.clock()
	}
	effectiveDate = domain.StartOfDay(effectiveDate)
	if err := s.repository.RecordCancellation(ctx, expenseID, effectiveDate); err != nil {
		return domain.Expense{}, fmt.Errorf("cancel expense: %w", err)
	}
	expense.CancelledFrom = &effectiveDate
	return expense, nil
}

// SkipInstallment drops a single installment (e.g. the month you will not pay) without
// touching the rest of the series.
func (s *ExpenseService) SkipInstallment(ctx context.Context, expenseID int64, installmentNumber int) (domain.Expense, error) {
	expense, err := s.repository.FindByID(ctx, expenseID)
	if err != nil {
		return domain.Expense{}, err
	}
	if !expense.HasInstallment(installmentNumber) {
		return domain.Expense{}, domain.InvalidInputf("expense %d has no installment %d", expenseID, installmentNumber)
	}
	if slices.Contains(expense.SkippedInstallments, installmentNumber) {
		return domain.Expense{}, fmt.Errorf("%w: installment %d is already skipped", domain.ErrConflict, installmentNumber)
	}
	if err := s.repository.RecordSkippedInstallment(ctx, expenseID, installmentNumber); err != nil {
		return domain.Expense{}, fmt.Errorf("skip installment: %w", err)
	}
	expense.SkippedInstallments = append(expense.SkippedInstallments, installmentNumber)
	return expense, nil
}

// List pages through expenses by ID. requestedLimit 0 = DefaultPageSize.
func (s *ExpenseService) List(ctx context.Context, afterID int64, requestedLimit int) (domain.ExpensePage, error) {
	limit, err := resolvePageSize(requestedLimit)
	if err != nil {
		return domain.ExpensePage{}, err
	}
	expenses, err := s.repository.ListAfter(ctx, afterID, limit+1) // +1 reveals whether there is a next page
	if err != nil {
		return domain.ExpensePage{}, fmt.Errorf("list expenses: %w", err)
	}
	page := domain.ExpensePage{Expenses: expenses}
	if len(expenses) > limit {
		page.Expenses = expenses[:limit]
		page.NextAfterID = expenses[limit-1].ID
	}
	return page, nil
}
