package cashbalance

import (
	"context"
	"errors"
	"math"
	"strings"
	"time"

	"motiva-erp/backend/src/features/data/database"
	"motiva-erp/backend/src/features/data/modules/folio"
	"motiva-erp/backend/src/features/data/modules/users"
	"motiva-erp/backend/src/features/data/repository"
	"motiva-erp/backend/src/interfaces/controller"
	"motiva-erp/backend/src/interfaces/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

/**
 * Get the general program balance (the active one without user),
 * amount is stored in cents
 */
func GetGeneralBalance(ctx context.Context) (*controller.CashBalancePreview, error) {
	var (
		amount  int
		preview = &controller.CashBalancePreview{}
	)

	err := database.GetPool().QueryRow(ctx, repository.CbQryGetGeneralBalance).Scan(&amount, &preview.LastUpdate)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.CbErrNotFound
		}

		return nil, err
	}

	preview.Amount = float64(amount) / 100

	return preview, nil
}

/**
 * Deposit or withdrawal on a balance (the general one when there is no owner,
 * or the one of an investor), in one transaction:
 * - locks the balance row so movements are applied one by one
 * - validates the new amount (withdrawal can't exceed the balance)
 * - updates the balance & creates the movement with its folio
 * Movement has no origin payment nor target loan
 */
func CreateMovement(ctx context.Context, user *models.User, ownerID *uuid.UUID, movement string, amount float64) (*controller.CashBalancePreview, error) {
	cents := int(math.Round(amount * 100))

	tx, err := database.GetPool().Begin(ctx)

	if err != nil {
		return nil, err
	}

	defer tx.Rollback(ctx)

	var (
		balanceID uuid.UUID
		current   int
	)

	if err = tx.QueryRow(ctx, repository.CbQryLockBalance, ownerID).Scan(&balanceID, &current); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.CbErrNotFound
		}

		return nil, err
	}

	next := current

	switch movement {
	case repository.CbMovementDeposit:
		next = current + cents

		if next > repository.CbMaxAmountCents {
			return nil, repository.CbErrLimit
		}
	case repository.CbMovementWithdrawal:
		next = current - cents

		if next < 0 {
			return nil, repository.CbErrInsufficient
		}

		// on the balance of an investor, the money of its active investments can't be withdrawn
		if ownerID != nil {
			var invested int64

			if err = tx.QueryRow(ctx, repository.CbQryInvestedByBalance, balanceID).Scan(&invested); err != nil {
				return nil, err
			}

			if int64(next) < invested {
				return nil, repository.CbErrInsufficientAvailable
			}
		}
	}

	folioValue, err := folio.NextMovement(ctx, tx)

	if err != nil {
		return nil, err
	}

	now := time.Now()

	if _, err = tx.Exec(ctx, repository.CbQryUpdateBalance, next, now, balanceID); err != nil {
		return nil, err
	}

	if _, err = tx.Exec(ctx, repository.CbQryInsertMovement, folioValue, cents, movement, balanceID, user.ID); err != nil {
		return nil, err
	}

	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &controller.CashBalancePreview{Amount: float64(next) / 100, LastUpdate: now}, nil
}

/**
 * Page of general balance movements, newest first. Each item
 * carries its external references (status & user who executed it)
 */
func GetMovements(ctx context.Context, ownerID *uuid.UUID, investmentID *uuid.UUID, page int, size int) (*controller.MovementsPagePreview, error) {
	pool := database.GetPool()
	result := &controller.MovementsPagePreview{
		Items: []*controller.MovementPreview{},
		Page:  page,
		Size:  size,
	}

	if err := pool.QueryRow(ctx, repository.CbQryCountMovements, ownerID, investmentID).Scan(&result.Total); err != nil {
		return nil, err
	}

	rows, err := pool.Query(ctx, repository.CbQryGetMovements, ownerID, investmentID, size, (page-1)*size)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	for rows.Next() {
		var amount int

		item := &controller.MovementPreview{
			Status: &controller.MovementStatusPreview{},
			User:   &controller.MovementUserPreview{},
		}

		err = rows.Scan(
			&item.ID,
			&item.Folio,
			&amount,
			&item.Type,
			&item.CreatedAt,
			&item.Status.Slug,
			&item.Status.Title,
			&item.User.Fullname,
			&item.User.Username,
			&item.User.Profile,
		)

		if err != nil {
			return nil, err
		}

		item.Folio = strings.TrimSpace(item.Folio)
		item.Amount = float64(amount) / 100

		result.Items = append(result.Items, item)
	}

	return result, rows.Err()
}

/**
 * Investor whose balance is going to be used. Only users in the allowed
 * profiles can be read, only investors have a balance and it is created
 * when missing (legacy investors)
 */
func loadInvestor(ctx context.Context, id uuid.UUID, profiles []string) (*controller.UserDetailPreview, error) {
	user, err := users.GetByID(ctx, id, profiles)

	if err != nil {
		return nil, err
	}

	if user.Profile != repository.ProfileInvestor {
		return nil, repository.CbErrNotInvestor
	}

	if _, err = database.GetPool().Exec(ctx, repository.CbQryEnsureInvestorBalance, id); err != nil {
		return nil, err
	}

	return user, nil
}

/**
 * Cash balance of an investor (amount is stored in cents)
 */
func GetInvestorBalance(ctx context.Context, id uuid.UUID, profiles []string) (*controller.InvestorBalancePreview, error) {
	user, err := loadInvestor(ctx, id, profiles)

	if err != nil {
		return nil, err
	}

	var amount int

	preview := &controller.InvestorBalancePreview{Fullname: user.Fullname, Since: user.CreatedAt}

	err = database.GetPool().QueryRow(ctx, repository.CbQryGetInvestorBalance, id).Scan(&amount, &preview.LastUpdate)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.CbErrNotFound
		}

		return nil, err
	}

	preview.Amount = float64(amount) / 100

	if preview.Available, err = availableAmount(ctx, id, amount); err != nil {
		return nil, err
	}

	pool := database.GetPool()

	if err = pool.QueryRow(ctx, repository.CcQryActiveInvestmentsByUser, id).Scan(&preview.ActiveInvestments); err != nil {
		return nil, err
	}

	if err = pool.QueryRow(ctx, repository.CcQryPendingByUser, id).Scan(&preview.PendingCancellation); err != nil {
		return nil, err
	}

	if preview.Resolution, err = recentResolution(ctx, id); err != nil {
		return nil, err
	}

	return preview, nil
}

/**
 * Answer of the last cancellation request of an investor, only while it is
 * recent (see CcResolutionVisible), nil otherwise
 */
func recentResolution(ctx context.Context, id uuid.UUID) (*controller.CancellationResolutionPreview, error) {
	resolution := &controller.CancellationResolutionPreview{}
	since := time.Now().Add(-repository.CcResolutionVisible)

	err := database.GetPool().QueryRow(ctx, repository.CcQryRecentResolution, id, since).Scan(&resolution.Status, &resolution.ResponseDate)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return resolution, nil
}

/**
 * Amount (currency units) of the balance of an investor that isn't locked
 * by its active investments
 */
func availableAmount(ctx context.Context, id uuid.UUID, amountCents int) (float64, error) {
	var invested int64

	if err := database.GetPool().QueryRow(ctx, repository.CbQryInvestedByUser, id).Scan(&invested); err != nil {
		return 0, err
	}

	return float64(int64(amountCents)-invested) / 100, nil
}

/**
 * Deposit or withdrawal on the balance of an investor, returns the updated
 * balance. The movement is registered with the user that executes it.
 */
func CreateInvestorMovement(ctx context.Context, executor *models.User, id uuid.UUID, profiles []string, movement string, amount float64) (*controller.InvestorBalancePreview, error) {
	if _, err := loadInvestor(ctx, id, profiles); err != nil {
		return nil, err
	}

	if _, err := CreateMovement(ctx, executor, &id, movement, amount); err != nil {
		return nil, err
	}

	return GetInvestorBalance(ctx, id, profiles)
}

/**
 * Page of the movements of the balance of an investor (newest first)
 */
func GetInvestorMovements(ctx context.Context, id uuid.UUID, profiles []string, page int, size int) (*controller.MovementsPagePreview, error) {
	if _, err := loadInvestor(ctx, id, profiles); err != nil {
		return nil, err
	}

	return GetMovements(ctx, &id, nil, page, size)
}

/**
 * Page of the movements related to one investment of an investor
 */
func GetInvestmentMovements(ctx context.Context, id uuid.UUID, investmentID uuid.UUID, profiles []string, page int, size int) (*controller.MovementsPagePreview, error) {
	if _, err := loadInvestor(ctx, id, profiles); err != nil {
		return nil, err
	}

	var exists int

	if err := database.GetPool().QueryRow(ctx, repository.CbQryInvestmentOfOwner, investmentID, id).Scan(&exists); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.CbErrInvestmentNotFound
		}

		return nil, err
	}

	return GetMovements(ctx, &id, &investmentID, page, size)
}
