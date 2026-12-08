package loans

import (
	"context"
	"errors"
	"time"

	"motiva-erp/backend/src/features/data/database"
	"motiva-erp/backend/src/features/data/modules/folio"
	"motiva-erp/backend/src/features/data/modules/kpis"
	"motiva-erp/backend/src/features/data/repository"
	"motiva-erp/backend/src/interfaces/controller"
	"motiva-erp/backend/src/interfaces/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

/**
 * Cancels an approved loan that wasn't handed over & has no payments: it & its payments end as cancelled
 * & every place that lent gets its money back with a deposit. The money of an investment that isn't
 * active anymore goes to the general cash balance, which already paid it to the investor when the
 * investment was cancelled.
 */
func Cancel(ctx context.Context, executor *models.User, loanID uuid.UUID) error {
	tx, err := database.GetPool().Begin(ctx)

	if err != nil {
		return err
	}

	defer tx.Rollback(ctx)

	if err = tx.QueryRow(ctx, repository.LnQryLockCancellable, loanID).Scan(&loanID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return repository.LnErrNotCancellable
		}

		return err
	}

	type lent struct {
		amount     int64
		balance    uuid.UUID
		owner      *uuid.UUID
		investment *uuid.UUID
		active     bool
	}

	rows, err := tx.Query(ctx, repository.LnQryLentBy, loanID)

	if err != nil {
		return err
	}

	parts, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (lent, error) {
		var part lent

		err := row.Scan(&part.amount, &part.balance, &part.owner, &part.investment, &part.active)

		return part, err
	})

	if err != nil {
		return err
	}

	var (
		general   uuid.UUID
		noOwner   *uuid.UUID
		now       = time.Now()
		generalIn int
	)

	// the general balance is locked first & the investors after it
	if err = tx.QueryRow(ctx, repository.CbQryLockBalance, noOwner).Scan(&general, &generalIn); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return repository.CbErrNotFound
		}

		return err
	}

	for _, part := range parts {
		balance, investment := part.balance, part.investment

		if part.owner != nil && !part.active {
			balance, investment = general, nil
		}

		var (
			locked  uuid.UUID
			current int
			owner   = part.owner
		)

		if balance == general {
			owner = nil
		}

		if err = tx.QueryRow(ctx, repository.CbQryLockBalance, owner).Scan(&locked, &current); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return repository.CbErrNotFound
			}

			return err
		}

		after := int64(current) + part.amount

		if after > int64(repository.CbMaxAmountCents) {
			return repository.CbErrLimit
		}

		number, err := folio.NextMovement(ctx, tx)

		if err != nil {
			return err
		}

		if _, err = tx.Exec(ctx, repository.LnQryInsertReturn, number, int(part.amount), locked, investment, loanID, executor.ID); err != nil {
			return err
		}

		if _, err = tx.Exec(ctx, repository.CbQryUpdateBalance, int(after), now, locked); err != nil {
			return err
		}

		if investment != nil {
			if _, err = tx.Exec(ctx, repository.LnQryReturnToInvestment, int(part.amount), now, *investment); err != nil {
				return err
			}
		}
	}

	if _, err = tx.Exec(ctx, repository.LnQryCancel, loanID); err != nil {
		return err
	}

	if _, err = tx.Exec(ctx, repository.LnQryCancelPayments, loanID); err != nil {
		return err
	}

	if err = tx.Commit(ctx); err != nil {
		return err
	}

	kpis.Touch()

	return nil
}

/**
 * Marks the rows of the loans that can still be cancelled
 */
func loadRowsCancellable(ctx context.Context, items []*controller.LoanRowPreview) error {
	if len(items) == 0 {
		return nil
	}

	ids := make([]uuid.UUID, len(items))
	byID := make(map[uuid.UUID]*controller.LoanRowPreview, len(items))

	for index, item := range items {
		ids[index] = item.ID
		byID[item.ID] = item
	}

	rows, err := database.GetPool().Query(ctx, repository.LnQryRowsCancellable, ids)

	if err != nil {
		return err
	}

	found, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])

	if err != nil {
		return err
	}

	for _, id := range found {
		byID[id].Cancellable = true
	}

	return nil
}
