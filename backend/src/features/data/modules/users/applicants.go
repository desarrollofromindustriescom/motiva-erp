package users

import (
	"context"
	"errors"
	"strings"

	"motiva-erp/backend/src/features/data/database"
	"motiva-erp/backend/src/features/data/modules/kpis"
	"motiva-erp/backend/src/features/data/repository"
	"motiva-erp/backend/src/interfaces/controller"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

/**
 * A name to compare it: without accents, capital letters or extra spaces
 */
func comparableName(fullname string) string {
	words := strings.Fields(fullname)

	for index, word := range words {
		words[index] = normalizeWord(word)
	}

	return strings.Join(words, " ")
}

/**
 * Registers who asks for a loan on the website as a pending borrower, in the transaction of the loan. When
 * there is already a user with the same CURP & name nothing is saved. Its password is random & nobody
 * knows it: once it is active an administrator generates the one it will receive.
 */
func CreateApplicant(ctx context.Context, tx pgx.Tx, payload *controller.LoanRequestPayload) (uuid.UUID, error) {
	curp := strings.ToUpper(payload.CURP)
	fullname := strings.Join(strings.Fields(payload.Fullname), " ")

	if _, err := tx.Exec(ctx, repository.UsrQryLockApplicants); err != nil {
		return uuid.Nil, err
	}

	rows, err := tx.Query(ctx, repository.UsrQryNamesByCURP, curp)

	if err != nil {
		return uuid.Nil, err
	}

	names, err := pgx.CollectRows(rows, pgx.RowTo[string])

	if err != nil {
		return uuid.Nil, err
	}

	for _, name := range names {
		if comparableName(name) == comparableName(fullname) {
			return uuid.Nil, repository.UsrErrAlreadyRegistered
		}
	}

	password, err := generatePassword()

	if err != nil {
		return uuid.Nil, err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	if err != nil {
		return uuid.Nil, err
	}

	for range repository.UsrMaxUsernameAttempts {
		// a savepoint: a username already taken doesn't abort the whole transaction
		attempt, err := tx.Begin(ctx)

		if err != nil {
			return uuid.Nil, err
		}

		var id uuid.UUID

		err = attempt.QueryRow(
			ctx,
			repository.UsrQryCreateApplicant,
			fullname,
			buildUsername(fullname, repository.ProfileBorrower),
			string(hash),
			payload.PhoneNumber,
			curp,
			strings.TrimSpace(payload.Address),
			strings.ToLower(payload.Email),
		).Scan(&id)

		if err == nil {
			return id, attempt.Commit(ctx)
		}

		if rollback := attempt.Rollback(ctx); rollback != nil {
			return uuid.Nil, rollback
		}

		var pgErr *pgconn.PgError

		if !errors.As(err, &pgErr) || pgErr.ConstraintName != repository.UsrConstraintUsername {
			return uuid.Nil, err
		}
	}

	return uuid.Nil, repository.UsrErrUsernameAttempts
}

/**
 * Activates a user that was rejected by mistake. Only the user changes: its rejected loan stays as it
 * is, a new one can be registered. Only users in the allowed profiles.
 */
func ApproveRejected(ctx context.Context, id uuid.UUID, profiles []string) error {
	if _, err := GetByID(ctx, id, profiles); err != nil {
		return err
	}

	tag, err := database.GetPool().Exec(ctx, repository.UsrQryApproveRejected, id)

	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return repository.UsrErrNotRejected
	}

	kpis.Touch()

	return nil
}
