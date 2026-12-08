package loans

import (
	"context"
	"time"

	"motiva-erp/backend/src/features/data/database"
	"motiva-erp/backend/src/features/data/modules/folio"
	"motiva-erp/backend/src/features/data/modules/kpis"
	"motiva-erp/backend/src/features/data/modules/users"
	"motiva-erp/backend/src/features/data/repository"
	"motiva-erp/backend/src/interfaces/controller"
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
