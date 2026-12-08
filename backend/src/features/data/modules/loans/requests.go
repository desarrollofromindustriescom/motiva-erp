package loans

import (
	"context"
	"errors"
	"time"

	"motiva-erp/backend/src/features/data/database"
	"motiva-erp/backend/src/features/data/modules/folio"
	"motiva-erp/backend/src/features/data/modules/kpis"
	"motiva-erp/backend/src/features/data/modules/users"
	"motiva-erp/backend/src/features/data/repository"
	"motiva-erp/backend/src/interfaces/controller"
	"motiva-erp/backend/src/interfaces/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

/**
 * Loan asked for on the website: who asks is registered as a pending user & its loan as requested, both or
 * none. No money moves until an administrator approves it.
 */
func Request(ctx context.Context, payload *controller.LoanRequestPayload) error {
	amount, ok := toCents(payload.Amount)

	if !ok {
		return repository.LnErrFundsMismatch
	}

	if !validTerms(payload.Type, payload.NoPayments) {
		return repository.LnErrPaymentsInvalid
	}

	tx, err := database.GetPool().Begin(ctx)

	if err != nil {
		return err
	}

	defer tx.Rollback(ctx)

	interest, err := activeSetting(ctx, tx, settingSlug(payload.Type, "rate", payload.NoPayments))

	if err != nil {
		return err
	}

	if total, _ := quote(amount, interest.value, payload.NoPayments); total > int64(repository.CbMaxAmountCents) {
		return repository.LnErrAmountTooLarge
	}

	applicant, err := users.CreateApplicant(ctx, tx, payload)

	if err != nil {
		return err
	}

	number, err := folio.NextLoan(ctx, tx)

	if err != nil {
		return err
	}

	if _, err = tx.Exec(ctx, repository.LnQryInsertRequest, number, time.Now(), int(amount), payload.Type, payload.NoPayments, interest.id, applicant); err != nil {
		return err
	}

	if err = tx.Commit(ctx); err != nil {
		return err
	}

	kpis.Touch()

	return nil
}

/**
 * Rejects a loan asked for on the website: the loan & its applicant end as rejected, both or none.
 * A requested loan never took money, so none moves.
 */
func Reject(ctx context.Context, executor *models.User, loanID uuid.UUID) error {
	tx, err := database.GetPool().Begin(ctx)

	if err != nil {
		return err
	}

	defer tx.Rollback(ctx)

	var (
		status    string
		applicant uuid.UUID
	)

	// the loan is locked so it can't be approved at the same time
	err = tx.QueryRow(ctx, repository.LnQryLockPending, loanID).Scan(&loanID, new(string), new(int), new(string), new(int), new(uuid.UUID), &status, &applicant)

	if errors.Is(err, pgx.ErrNoRows) || (err == nil && status != "requested") {
		return repository.LnErrNotRequested
	}

	if err != nil {
		return err
	}

	if _, err = tx.Exec(ctx, repository.LnQryReject, loanID, time.Now(), executor.ID); err != nil {
		return err
	}

	if _, err = tx.Exec(ctx, repository.UsrQryRejectApplicant, applicant); err != nil {
		return err
	}

	if err = tx.Commit(ctx); err != nil {
		return err
	}

	kpis.Touch()

	return nil
}
