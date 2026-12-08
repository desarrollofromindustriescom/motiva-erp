package loans

import (
	"context"
	"errors"
	"math"
	"motiva-erp/backend/src/features/data/modules/kpis"
	"slices"
	"strconv"
	"strings"
	"time"

	"motiva-erp/backend/src/features/data/database"
	"motiva-erp/backend/src/features/data/modules/folio"
	"motiva-erp/backend/src/features/data/repository"
	"motiva-erp/backend/src/interfaces/controller"
	"motiva-erp/backend/src/interfaces/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// stored percentages are multiplied by 1000 (10% -> 10000)
const rateScale int64 = 100_000

type rate struct {
	id    uuid.UUID
	value int64
}

// money that leaves one place for a loan, in cents
type investorFund struct {
	id     uuid.UUID
	amount int64
}

type funds struct {
	general   int64
	investors []investorFund
}

func toCents(value float64) (int64, bool) {
	scaled := value * 100

	if math.Abs(scaled-math.Round(scaled)) > 1e-6 {
		return 0, false
	}

	return int64(math.Round(scaled)), true
}

/**
 * Day (at 00:00) of the payment number `number` of a loan that starts on `from`: a week
 * after the previous one on weekly loans (same weekday), two weeks after on biweekly ones (same
 * weekday too) & a month after on monthly ones
 * (same day of the month, or the last day of a shorter month: Jan 31 -> Feb 28)
 */
func paymentDate(from time.Time, loanType string, number int) time.Time {
	year, month, day := from.Date()

	if loanType == repository.LnTypeBiweekly {
		return time.Date(year, month, day+14*number, 0, 0, 0, 0, from.Location())
	}

	if loanType != repository.LnTypeMonthly {
		return time.Date(year, month, day+7*number, 0, 0, 0, 0, from.Location())
	}

	// day 0 of the next month is the last day of the month
	last := time.Date(year, month+time.Month(number)+1, 0, 0, 0, 0, 0, from.Location())

	return time.Date(last.Year(), last.Month(), min(day, last.Day()), 0, 0, 0, 0, from.Location())
}

/**
 * Moment a loan is over: when the day of its last payment ends. The investments
 * used for it must close after it.
 */
func endDate(from time.Time, loanType string, noPayments int) time.Time {
	return paymentDate(from, loanType, noPayments).AddDate(0, 0, 1)
}

/**
 * Creates the payments of an approved loan, all of them pending: the regular amount
 * for each one except the last, which takes what is left so they add up to the total
 */
func createPayments(ctx context.Context, tx pgx.Tx, loanID uuid.UUID, loanType string, noPayments int, total int64, payment int64, from time.Time) error {
	amounts := make([]int32, noPayments)
	dates := make([]time.Time, noPayments)

	for i := range noPayments {
		amounts[i] = int32(payment)
		dates[i] = paymentDate(from, loanType, i+1)
	}

	amounts[noPayments-1] = int32(total - payment*int64(noPayments-1))

	_, err := tx.Exec(ctx, repository.LnQryInsertPayments, amounts, dates, loanID)

	return err
}

func validTerms(loanType string, noPayments int) bool {
	switch loanType {
	case repository.LnTypeMonthly:
		return noPayments >= 1 && noPayments <= repository.LnMaxMonthlyPayments
	case repository.LnTypeBiweekly:
		return noPayments >= 1 && noPayments <= repository.LnMaxBiweeklyPayments
	case repository.LnTypeWeekly:
		return noPayments >= 1 && noPayments <= repository.LnMaxWeeklyPayments
	}

	return false
}

func settingSlug(loanType string, kind string, noPayments int) string {
	return loanType + "_loan_" + kind + "_" + strconv.Itoa(noPayments)
}

type querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func activeSetting(ctx context.Context, db querier, slug string) (*rate, error) {
	found := &rate{}

	if err := db.QueryRow(ctx, repository.LnQryActiveSetting, slug).Scan(&found.id, &found.value); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.LnErrRateNotFound
		}

		return nil, err
	}

	return found, nil
}

/**
 * Total to pay (cents) of a loan & what each payment is: the rate is
 * applied once over the amount & the total is split between the payments
 */
func quote(amount int64, rateValue int64, noPayments int) (total int64, payment int64) {
	total = (amount*(rateScale+rateValue) + rateScale/2) / rateScale
	payment = (total + int64(noPayments)/2) / int64(noPayments)

	return total, payment
}

/**
 * Interest of some terms & the money that can be lent to a loan with them:
 * the general cash balance & the investors with free money in investments
 * that close after the last payment
 */
func GetFunds(ctx context.Context, loanType string, noPayments int) (*controller.LoanFundsPreview, error) {
	if !validTerms(loanType, noPayments) {
		return nil, repository.LnErrPaymentsInvalid
	}

	pool := database.GetPool()

	interest, err := activeSetting(ctx, pool, settingSlug(loanType, "rate", noPayments))

	if err != nil {
		return nil, err
	}

	preview := &controller.LoanFundsPreview{
		Rate:      float64(interest.value) / 1000,
		Investors: []*controller.LoanInvestorFundPreview{},
	}

	var general int

	if err = pool.QueryRow(ctx, repository.CbQryGetGeneralBalance).Scan(&general, new(time.Time)); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.CbErrNotFound
		}

		return nil, err
	}

	preview.GeneralAvailable = float64(general) / 100

	rows, err := pool.Query(ctx, repository.LnQryFundsInvestors, endDate(time.Now(), loanType, noPayments))

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	for rows.Next() {
		var available int64

		item := &controller.LoanInvestorFundPreview{}

		if err = rows.Scan(&item.ID, &item.Fullname, &available); err != nil {
			return nil, err
		}

		item.Available = float64(available) / 100
		preview.Investors = append(preview.Investors, item)
	}

	return preview, rows.Err()
}

func parseFunds(payload *controller.LoanFundsPayload) (*funds, error) {
	result := &funds{investors: []investorFund{}}

	general, ok := toCents(payload.General)

	if !ok {
		return nil, repository.LnErrFundsMismatch
	}

	result.general = general

	seen := map[uuid.UUID]bool{}

	for _, item := range payload.Investors {
		id, err := uuid.Parse(item.InvestorID)
		amount, ok := toCents(item.Amount)

		// an investor can only be once, so its funds are always distributed together
		if err != nil || !ok || amount <= 0 || seen[id] {
			return nil, repository.LnErrFundsMismatch
		}

		seen[id] = true
		result.investors = append(result.investors, investorFund{id: id, amount: amount})
	}

	// always lock the balances in the same order
	slices.SortFunc(result.investors, func(a, b investorFund) int {
		return strings.Compare(a.id.String(), b.id.String())
	})

	return result, nil
}

/**
 * Takes the money of the funds for a loan, in the transaction of its approval:
 * - the general cash balance is locked first & the investors after it, one by one
 * - the money of an investor is taken from its eligible investments, the ones with
 *   the longest term first, so one investor can give money from several of them
 * - each place has its own withdrawal with the loan that receives it, a detail of
 *   the loan & the amount that leaves the balance (& the investment)
 */
func takeFunds(ctx context.Context, tx pgx.Tx, executor *models.User, loanID uuid.UUID, loanType string, noPayments int, amount int64, interest *rate, taken *funds) error {
	var total int64 = taken.general

	for _, item := range taken.investors {
		total += item.amount
	}

	if total != amount {
		return repository.LnErrFundsMismatch
	}

	now := time.Now()
	limit := endDate(now, loanType, noPayments)

	investorRate, err := activeSetting(ctx, tx, settingSlug(loanType, "investor", noPayments))

	if err != nil {
		return err
	}

	move := func(balanceID uuid.UUID, investmentID *uuid.UUID, cents int64) error {
		number, err := folio.NextMovement(ctx, tx)

		if err != nil {
			return err
		}

		_, err = tx.Exec(ctx, repository.LnQryInsertMovement, number, int(cents), balanceID, investmentID, loanID, executor.ID)

		return err
	}

	if taken.general > 0 {
		var (
			balanceID uuid.UUID
			current   int
			noOwner   *uuid.UUID
		)

		if err = tx.QueryRow(ctx, repository.CbQryLockBalance, noOwner).Scan(&balanceID, &current); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return repository.CbErrNotFound
			}

			return err
		}

		if taken.general > int64(current) {
			return repository.LnErrFundsInsufficent
		}

		if err = move(balanceID, nil, taken.general); err != nil {
			return err
		}

		if _, err = tx.Exec(ctx, repository.CbQryUpdateBalance, int(int64(current)-taken.general), now, balanceID); err != nil {
			return err
		}

		// the general cash has no investor percentage
		if _, err = tx.Exec(ctx, repository.LnQryInsertDetail, int(taken.general), nil, nil, balanceID, loanID); err != nil {
			return err
		}
	}

	for _, item := range taken.investors {
		var (
			balanceID uuid.UUID
			current   int
		)

		if err = tx.QueryRow(ctx, repository.LnQryLockInvestorBalance, item.id).Scan(&balanceID, &current); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return repository.LnErrFundsInsufficent
			}

			return err
		}

		rows, err := tx.Query(ctx, repository.LnQryEligibleInvestments, balanceID, limit)

		if err != nil {
			return err
		}

		type part struct {
			id     uuid.UUID
			amount int64
		}

		var (
			parts     []part
			remaining = item.amount
		)

		for rows.Next() {
			var (
				investmentID uuid.UUID
				free         int64
			)

			if err = rows.Scan(&investmentID, &free); err != nil {
				rows.Close()
				return err
			}

			if remaining == 0 {
				continue
			}

			share := part{id: investmentID, amount: min(free, remaining)}

			parts = append(parts, share)
			remaining -= share.amount
		}

		rows.Close()

		if err = rows.Err(); err != nil {
			return err
		}

		// not enough free money in the investments that can be used
		if remaining > 0 || item.amount > int64(current) {
			return repository.LnErrFundsInsufficent
		}

		for _, share := range parts {
			if err = move(balanceID, &share.id, share.amount); err != nil {
				return err
			}

			if _, err = tx.Exec(ctx, repository.LnQryUpdateInvestment, int(share.amount), now, share.id); err != nil {
				return err
			}

			if _, err = tx.Exec(ctx, repository.LnQryInsertDetail, int(share.amount), investorRate.id, share.id, balanceID, loanID); err != nil {
				return err
			}
		}

		if _, err = tx.Exec(ctx, repository.CbQryUpdateBalance, int(int64(current)-item.amount), now, balanceID); err != nil {
			return err
		}
	}

	return nil
}

func preview(id uuid.UUID, number string, amount int64, loanType string, noPayments int, interest *rate, status string) *controller.LoanPreview {
	total, payment := quote(amount, interest.value, noPayments)

	return &controller.LoanPreview{
		ID:         id,
		Folio:      strings.TrimSpace(number),
		Amount:     float64(amount) / 100,
		Type:       loanType,
		NoPayments: noPayments,
		Rate:       float64(interest.value) / 1000,
		Total:      float64(total) / 100,
		PaymentAmt: float64(payment) / 100,
		Status:     status,
	}
}

/**
 * Creates a loan in one transaction. Without funds it is saved as pending (no
 * money moves). With funds it is approved right away: the money is taken from
 * the funds & the loan is active, with the user that approves as its resolver.
 */
func Create(ctx context.Context, executor *models.User, payload *controller.NewLoanPayload) (*controller.LoanPreview, error) {
	return save(ctx, executor, payload, nil)
}

/**
 * Changes a pending loan (borrower, amount, type & number of payments, ex: because the
 * borrower or the lenders changed) & continues it: without funds it stays pending, with
 * them it is approved the same way as a new one. It keeps its folio & request date.
 */
func Update(ctx context.Context, executor *models.User, id uuid.UUID, payload *controller.NewLoanPayload) (*controller.LoanPreview, error) {
	return save(ctx, executor, payload, &id)
}

// registers a new loan or, with an id, replaces the data of a pending one
func save(ctx context.Context, executor *models.User, payload *controller.NewLoanPayload, existing *uuid.UUID) (*controller.LoanPreview, error) {
	amount, ok := toCents(payload.Amount)

	if !ok {
		return nil, repository.LnErrFundsMismatch
	}

	if !validTerms(payload.Type, payload.NoPayments) {
		return nil, repository.LnErrPaymentsInvalid
	}

	borrowerID, err := uuid.Parse(payload.BorrowerID)

	if err != nil {
		return nil, repository.LnErrBorrowerInvalid
	}

	var taken *funds

	if payload.Funds != nil {
		if taken, err = parseFunds(payload.Funds); err != nil {
			return nil, err
		}
	}

	tx, err := database.GetPool().Begin(ctx)

	if err != nil {
		return nil, err
	}

	defer tx.Rollback(ctx)

	var (
		loanID uuid.UUID
		number string
		status = "pending"
	)

	if existing != nil {
		var applicant uuid.UUID

		// only a pending or requested loan can change, it is locked so it can't be approved at the same time
		if err = tx.QueryRow(ctx, repository.LnQryLockPending, *existing).Scan(&loanID, &number, new(int), new(string), new(int), new(uuid.UUID), &status, &applicant); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, repository.LnErrNotPending
			}

			return nil, err
		}

		// a requested loan is always of who asked for it
		if status == "requested" && borrowerID != applicant {
			return nil, repository.LnErrBorrowerInvalid
		}
	}

	// first the user & then the loan: approving a requested one activates its applicant
	if status == "requested" && taken != nil {
		if _, err = tx.Exec(ctx, repository.UsrQryActivateApplicant, borrowerID); err != nil {
			return nil, err
		}
	}

	// the applicant of a requested loan stays pending while the loan isn't approved
	if status != "requested" || taken != nil {
		if err = tx.QueryRow(ctx, repository.LnQryActiveBorrower, borrowerID).Scan(new(int)); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, repository.LnErrBorrowerInvalid
			}

			return nil, err
		}
	}

	interest, err := activeSetting(ctx, tx, settingSlug(payload.Type, "rate", payload.NoPayments))

	if err != nil {
		return nil, err
	}

	total, payment := quote(amount, interest.value, payload.NoPayments)

	if total > int64(repository.CbMaxAmountCents) {
		return nil, repository.LnErrAmountTooLarge
	}

	now := time.Now()

	if existing == nil {
		if number, err = folio.NextLoan(ctx, tx); err != nil {
			return nil, err
		}

		if err = tx.QueryRow(ctx, repository.LnQryInsert, number, now, int(amount), payload.Type, payload.NoPayments, interest.id, borrowerID).Scan(&loanID); err != nil {
			return nil, err
		}
	} else if _, err = tx.Exec(ctx, repository.LnQryUpdate, loanID, int(amount), payload.Type, payload.NoPayments, interest.id, borrowerID); err != nil {
		return nil, err
	}

	if taken != nil {
		if err = takeFunds(ctx, tx, executor, loanID, payload.Type, payload.NoPayments, amount, interest, taken); err != nil {
			return nil, err
		}

		if _, err = tx.Exec(ctx, repository.LnQryActivate, loanID, now, executor.ID); err != nil {
			return nil, err
		}

		if err = createPayments(ctx, tx, loanID, payload.Type, payload.NoPayments, total, payment, now); err != nil {
			return nil, err
		}

		status = "active"
	}

	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}

	kpis.Touch()

	return preview(loanID, number, amount, payload.Type, payload.NoPayments, interest, status), nil
}

/**
 * Approves a pending loan with the funds chosen for it, same as creating it with funds
 */
func Approve(ctx context.Context, executor *models.User, loanID uuid.UUID, payload *controller.LoanFundsPayload) (*controller.LoanPreview, error) {
	taken, err := parseFunds(payload)

	if err != nil {
		return nil, err
	}

	tx, err := database.GetPool().Begin(ctx)

	if err != nil {
		return nil, err
	}

	defer tx.Rollback(ctx)

	var (
		number     string
		amount     int
		loanType   string
		noPayments int
		rateID     uuid.UUID
		status     string
		borrowerID uuid.UUID
	)

	if err = tx.QueryRow(ctx, repository.LnQryLockPending, loanID).Scan(&loanID, &number, &amount, &loanType, &noPayments, &rateID, &status, &borrowerID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.LnErrNotPending
		}

		return nil, err
	}

	// first the user & then the loan
	if status == "requested" {
		if _, err = tx.Exec(ctx, repository.UsrQryActivateApplicant, borrowerID); err != nil {
			return nil, err
		}
	}

	// the loan keeps the interest it was requested with
	interest, err := settingByID(ctx, tx, rateID)

	if err != nil {
		return nil, err
	}

	if err = takeFunds(ctx, tx, executor, loanID, loanType, noPayments, int64(amount), interest, taken); err != nil {
		return nil, err
	}

	now := time.Now()

	if _, err = tx.Exec(ctx, repository.LnQryActivate, loanID, now, executor.ID); err != nil {
		return nil, err
	}

	total, payment := quote(int64(amount), interest.value, noPayments)

	if err = createPayments(ctx, tx, loanID, loanType, noPayments, total, payment, now); err != nil {
		return nil, err
	}

	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}

	kpis.Touch()

	return preview(loanID, number, int64(amount), loanType, noPayments, interest, "active"), nil
}

/**
 * Setting a loan points to, even when it was replaced by a newer one
 */
func settingByID(ctx context.Context, db querier, id uuid.UUID) (*rate, error) {
	found := &rate{id: id}

	if err := db.QueryRow(ctx, repository.LnQrySettingByID, id).Scan(&found.value); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.LnErrRateNotFound
		}

		return nil, err
	}

	return found, nil
}

/**
 * Arguments of the filters of the loans table for LnQryCount & LnQryGet
 */
func filterArgs(filters *controller.LoansFiltersPayload) ([]any, error) {
	borrowers := make([]uuid.UUID, 0, len(filters.Borrowers))

	for _, value := range filters.Borrowers {
		id, err := uuid.Parse(value)

		if err != nil {
			return nil, repository.LnErrBorrowerInvalid
		}

		borrowers = append(borrowers, id)
	}

	return []any{
		escapeLike(strings.TrimSpace(filters.Search)),
		borrowers,
		filters.IssueFrom, filters.IssueTo,
		filters.SettleFrom, filters.SettleTo,
		filters.RateMin, filters.RateMax,
		filters.PaymentsMin, filters.PaymentsMax,
		orEmpty(filters.WeeklyDays), orEmpty(filters.MonthlyDays),
		filters.WithVisits, filters.WithMora,
		filters.Type,
		orEmpty(filters.Payments),
		orEmpty(filters.Statuses),
		filters.AmountMin, filters.AmountMax,
		filters.TotalMin, filters.TotalMax,
	}, nil
}

/**
 * Rows of LnQryGet
 */
func scanLoanRows(rows pgx.Rows) ([]*controller.LoanRowPreview, error) {
	items := []*controller.LoanRowPreview{}

	for rows.Next() {
		var amount, total, rateValue int64

		item := &controller.LoanRowPreview{
			Borrower: &controller.LoanBorrowerPreview{},
			Status:   &controller.LoanStatusPreview{},
		}

		err := rows.Scan(
			&item.ID,
			&item.Folio,
			&item.Borrower.ID,
			&item.Borrower.Fullname,
			&item.Status.Slug,
			&item.Type,
			&amount,
			&total,
			&rateValue,
			&item.NoPayments,
			&item.CreatedAt,
			&item.Kind,
		)

		if err != nil {
			return nil, err
		}

		item.Folio = strings.TrimSpace(item.Folio)
		item.Status.Title = repository.LnStatusTitles[item.Status.Slug]
		item.Amount = float64(amount) / 100
		item.Total = float64(total) / 100
		item.Rate = float64(rateValue) / 1000

		items = append(items, item)
	}

	return items, rows.Err()
}

/**
 * Sets how every loan of the rows was handed over (agreements & loans without it keep null)
 */
func loadRowsPayment(ctx context.Context, items []*controller.LoanRowPreview) error {
	if len(items) == 0 {
		return nil
	}

	ids := make([]uuid.UUID, len(items))
	byID := make(map[uuid.UUID]*controller.LoanRowPreview, len(items))

	for index, item := range items {
		ids[index] = item.ID
		byID[item.ID] = item
	}

	rows, err := database.GetPool().Query(ctx, repository.LnQryRowsPayment, ids)

	if err != nil {
		return err
	}

	defer rows.Close()

	for rows.Next() {
		var (
			id      uuid.UUID
			payment string
		)

		if err = rows.Scan(&id, &payment); err != nil {
			return err
		}

		byID[id].Payment = &payment
	}

	return rows.Err()
}

/**
 * One page of loans with the combined filters of the table
 */
func GetPage(ctx context.Context, payload *controller.LoansQueryPayload) (*controller.LoansPagePreview, error) {
	pool := database.GetPool()

	// the loans that are late have their mora before they are listed
	if err := RefreshMora(ctx, nil); err != nil {
		return nil, err
	}

	args, err := filterArgs(&payload.LoansFiltersPayload)

	if err != nil {
		return nil, err
	}

	result := &controller.LoansPagePreview{
		Items: []*controller.LoanRowPreview{},
		Page:  payload.Page,
		Size:  payload.Size,
	}

	if err = pool.QueryRow(ctx, repository.LnQryCount, args...).Scan(&result.Total); err != nil {
		return nil, err
	}

	rows, err := pool.Query(ctx, repository.LnQryGet, append(args, payload.Order, payload.Size, (payload.Page-1)*payload.Size)...)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	if result.Items, err = scanLoanRows(rows); err != nil {
		return nil, err
	}

	if err = loadRowsPayment(ctx, result.Items); err != nil {
		return nil, err
	}

	if err = loadRowsCancellable(ctx, result.Items); err != nil {
		return nil, err
	}

	return result, nil
}

// a nil slice would be sent as NULL, the query expects an empty array
func orEmpty[T any](values []T) []T {
	if values == nil {
		return []T{}
	}

	return values
}

// escapes the LIKE wildcards so the search term is taken literally
func escapeLike(term string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(term)
}

func trimmedPtr(value *string) *string {
	if value == nil {
		return nil
	}

	result := strings.TrimSpace(*value)

	return &result
}

// part of `value` that is `share` of `whole`, rounded to cents
func proportion(value int64, share int64, whole int64) int64 {
	if whole <= 0 {
		return 0
	}

	return int64(math.Round(float64(value) * float64(share) / float64(whole)))
}

/**
 * Everything of one loan for its detail dialog. What has been paid back is split like this:
 * - the payments pay the capital & the interest in the same proportion as the total to pay
 * - each place that lent money gets the part of both that matches what it lent
 * - the investor gets back all of its capital & its own percentage of the interest, the
 *   rest of the interest is commission for the general cash balance
 */
func GetByID(ctx context.Context, id uuid.UUID) (*controller.LoanDetailPreview, error) {
	pool := database.GetPool()

	if err := RefreshMora(ctx, &id); err != nil {
		return nil, err
	}

	var amount, total, rateValue int64

	detail := &controller.LoanDetailPreview{
		Status:   &controller.LoanStatusPreview{},
		Borrower: &controller.LoanBorrowerDetailPreview{},
	}

	scan := func(query string) error {
		return pool.QueryRow(ctx, query, id).Scan(
			&detail.ID,
			&detail.Folio,
			&detail.Status.Slug,
			&detail.Type,
			&amount,
			&total,
			&rateValue,
			&detail.NoPayments,
			&detail.RequestDate,
			&detail.ResolutionDate,
			&detail.Borrower.ID,
			&detail.Borrower.Fullname,
			&detail.Borrower.Username,
			&detail.Borrower.PhoneNumber,
			&detail.Borrower.CURP,
			&detail.Borrower.Address,
			&detail.Borrower.Email,
		)
	}

	detail.Kind = "loan"

	err := scan(repository.LnQryGetByID)

	if errors.Is(err, pgx.ErrNoRows) {
		return getAgreementByID(ctx, id)
	}

	if err != nil {
		return nil, err
	}

	detail.Folio = strings.TrimSpace(detail.Folio)
	detail.Status.Title = repository.LnStatusTitles[detail.Status.Slug]
	detail.Borrower.CURP = trimmedPtr(detail.Borrower.CURP)
	detail.Rate = float64(rateValue) / 1000
	detail.Amount = float64(amount) / 100
	detail.Total = float64(total) / 100
	detail.Investors = []*controller.LoanLenderPreview{}

	var paid int64

	if err = pool.QueryRow(ctx, repository.LnQryPaid, id).Scan(&detail.FulfilledPayments, &paid); err != nil {
		return nil, err
	}

	// the capital & the interest of the loan are paid with the base part of the payments, what is over it are extras
	bases, extras, err := loanAbonos(ctx, id)

	if err != nil {
		return nil, err
	}

	var base int64

	for _, part := range bases {
		base += part
	}

	capital := proportion(base, amount, total)
	interest := base - capital

	detail.PaidCapital = float64(capital) / 100
	detail.PaidInterest = float64(interest) / 100
	detail.PaidExtras = float64(extras) / 100
	detail.Current = float64(paid) / 100

	detail.AgreementLoans = []*controller.AgreementLoanRefPreview{}

	var ticket *uuid.UUID

	if err = pool.QueryRow(ctx, repository.LnQryGetTicket, id).Scan(&detail.Payment, &ticket); err != nil {
		return nil, err
	}

	detail.HasTicket = ticket != nil

	// a loan that was cancelled says which agreement it went to
	var agreement controller.AgreementRefPreview

	if err = pool.QueryRow(ctx, repository.AgQryOfLoan, id).Scan(&agreement.ID, &agreement.Folio); err == nil {
		agreement.Folio = strings.TrimSpace(agreement.Folio)
		detail.Agreement = &agreement
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	return detail, loadLenders(ctx, detail, id, amount, rateValue, bases, extras)
}

/**
 * The base part of every payment made to the payments of a loan (in the order they were made) &
 * what was paid over the base amount of the payments (their extras)
 */
func loanAbonos(ctx context.Context, id uuid.UUID) ([]int64, int64, error) {
	rows, err := database.GetPool().Query(ctx, repository.LnQryLoanDeposits, id)

	if err != nil {
		return nil, 0, err
	}

	defer rows.Close()

	var extras int64

	bases := []int64{}

	for rows.Next() {
		var amount, original, before int64

		if err = rows.Scan(&amount, &original, &before); err != nil {
			return nil, 0, err
		}

		base, extra := baseAndExtra(amount, original, before)

		bases = append(bases, base)
		extras += extra
	}

	return bases, extras, rows.Err()
}

type lenderGroup struct {
	preview *controller.LoanLenderPreview
	balance uuid.UUID
	lent    int64
}

/**
 * Fills the places that lent money to the loan with what each one lent, owes & has got.
 * The share of each one is calculated like every payment was split (same rounding), what the
 * investors received is what really entered their balances & the rest of their shares is commission.
 */
func loadLenders(ctx context.Context, detail *controller.LoanDetailPreview, id uuid.UUID, amount int64, rateValue int64, bases []int64, extras int64) error {
	pool := database.GetPool()

	rows, err := pool.Query(ctx, repository.LnQryLenders, id)

	if err != nil {
		return err
	}

	defer rows.Close()

	// one group for the general cash balance & one for every investor, in the order of the payment split
	groups := []*lenderGroup{}
	byBalance := map[uuid.UUID]*lenderGroup{}

	for rows.Next() {
		var (
			fullname, username *string
			lent               int64
			balance            uuid.UUID
		)

		if err = rows.Scan(&fullname, &username, &lent, &balance); err != nil {
			return err
		}

		group, exists := byBalance[balance]

		if !exists {
			group = &lenderGroup{balance: balance, preview: &controller.LoanLenderPreview{Fullname: fullname, Username: username}}
			byBalance[balance] = group
			groups = append(groups, group)
		}

		group.lent += lent
	}

	if err = rows.Err(); err != nil {
		return err
	}

	rows.Close()

	// what each group has been paid: every payment made is divided between them
	lents := make([]int64, len(groups))
	shares := make([]int64, len(groups))

	for i, group := range groups {
		lents[i] = group.lent
	}

	for _, value := range bases {
		for i, part := range distribute(value, lents) {
			shares[i] += part
		}
	}

	deposited := map[uuid.UUID]int64{}

	totals, err := pool.Query(ctx, repository.LnQryDepositedByBalance, id)

	if err != nil {
		return err
	}

	defer totals.Close()

	for totals.Next() {
		var (
			balance uuid.UUID
			value   int64
		)

		if err = totals.Scan(&balance, &value); err != nil {
			return err
		}

		deposited[balance] = value
	}

	if err = totals.Err(); err != nil {
		return err
	}

	var (
		generalPaid, commission int64
		generalLent             int64
		hasGeneral              bool
	)

	for i, group := range groups {
		lender := group.preview

		lender.Lent = float64(group.lent) / 100
		lender.Debt = float64((group.lent*(rateScale+rateValue)+rateScale/2)/rateScale) / 100
		lender.Paid = float64(shares[i]) / 100

		if lender.Username == nil {
			hasGeneral = true
			generalPaid += shares[i]
			generalLent += group.lent

			continue
		}

		received := deposited[group.balance]
		kept := max(shares[i]-received, 0)

		lender.Received = float64(received) / 100
		lender.Commission = float64(kept) / 100
		commission += kept

		detail.Investors = append(detail.Investors, lender)
	}

	// the general cash balance shows up when it lent money or when it got commissions or extras
	if hasGeneral || commission > 0 || extras > 0 {
		detail.General = &controller.LoanLenderPreview{
			Lent:       float64(generalLent) / 100,
			Debt:       float64((generalLent*(rateScale+rateValue)+rateScale/2)/rateScale) / 100,
			Paid:       float64(generalPaid) / 100,
			Received:   float64(generalPaid+commission+extras) / 100,
			Commission: float64(commission) / 100,
			Extras:     float64(extras) / 100,
		}
	}

	return nil
}

type paymentRow struct {
	preview *controller.LoanPaymentPreview
	// cents, what the payment costs (with its extras), what it costs without them & what has been paid to it
	amount   int64
	original int64
	paid     int64
	// its day has passed
	overdue bool
}

type rowsQuerier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

// what part of a payment made now to this payment is base & what part are extras
func (row *paymentRow) split(cents int64) (int64, int64) {
	return baseAndExtra(cents, row.original, row.paid)
}

func (row *paymentRow) debt() int64 {
	return row.amount - row.paid
}

/**
 * Payments of a loan in order, each one with the state it is in. The next one is the
 * first that isn't paid in full, it is the only one that can receive a payment.
 */
func loadPayments(ctx context.Context, db rowsQuerier, id uuid.UUID) ([]*paymentRow, error) {
	rows, err := db.Query(ctx, repository.LnQryPayments, id)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	payments := []*paymentRow{}
	next := true

	for rows.Next() {
		var (
			lastPaid   *time.Time
			hasCapital bool
		)

		row := &paymentRow{preview: &controller.LoanPaymentPreview{Number: len(payments) + 1}}

		if err = rows.Scan(&row.preview.ID, &row.amount, &row.original, &row.preview.ExpectedDate, &row.paid, &lastPaid, &hasCapital, &row.overdue); err != nil {
			return nil, err
		}

		row.preview.Amount = float64(row.amount) / 100
		row.preview.Paid = float64(row.paid) / 100

		switch {
		case row.paid >= row.amount && hasCapital:
			row.preview.State, row.preview.PaidDate = "capital", lastPaid
		case row.paid >= row.amount:
			row.preview.State, row.preview.PaidDate = "paid", lastPaid
		case row.paid > 0:
			row.preview.State = "partial"
		case row.overdue:
			row.preview.State = "expired"
		default:
			row.preview.State = "pending"
		}

		if row.paid < row.amount && next {
			row.preview.IsNext = true
			next = false
		}

		payments = append(payments, row)
	}

	return payments, rows.Err()
}

func previews(rows []*paymentRow) []*controller.LoanPaymentPreview {
	result := make([]*controller.LoanPaymentPreview, 0, len(rows))

	for _, row := range rows {
		result = append(result, row.preview)
	}

	return result
}

/**
 * Payments of a loan in order, each one with the state it is in
 */
func GetPayments(ctx context.Context, id uuid.UUID) ([]*controller.LoanPaymentPreview, error) {
	pool := database.GetPool()

	if err := pool.QueryRow(ctx, repository.LnQryExists, id).Scan(new(int)); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.LnErrNotFound
		}

		return nil, err
	}

	if err := RefreshMora(ctx, &id); err != nil {
		return nil, err
	}

	rows, err := loadPayments(ctx, pool, id)

	if err != nil {
		return nil, err
	}

	return previews(rows), nil
}

/**
 * Pays part or all of the debt of the next payment of an active loan, in one transaction:
 * - the loan is locked so two payments can't be made at the same time
 * - only the next payment (the first that isn't paid in full) can be paid, never more than it owes
 * - it is saved as a payment detail: late when the day of the payment has passed, regular if not
 * - when the payment is paid in full it is marked as executed, & when it was the last one
 *   the loan is finished
 * - the money enters the balances of the places that lent it (see splitPayment): one deposit
 *   for the general cash balance, one for the commission & one for every investment, which also
 *   gets back its money (current amount) & its gain (current reward)
 * Returns the payments of the loan updated.
 */
func PayPayment(ctx context.Context, executor *models.User, loanID uuid.UUID, paymentID uuid.UUID, amount float64, receipt *Receipt) ([]*controller.LoanPaymentPreview, error) {
	return payPayment(ctx, executor, loanID, paymentID, paymentRequest{amount: amount, receipt: receipt})
}

/**
 * A borrower reports a payment to the next payment of its loan: it is saved as a pending payment detail, so it
 * doesn't count as paid (nothing is deposited & the payment doesn't change) until an administrator accepts it.
 * The same checks of a payment apply, & a payment can only have one pending payment at a time.
 */
func RequestPayment(ctx context.Context, loanID uuid.UUID, paymentID uuid.UUID, amount float64, receipt *Receipt) ([]*controller.LoanPaymentPreview, error) {
	return payPayment(ctx, nil, loanID, paymentID, paymentRequest{amount: amount, receipt: receipt, pending: true})
}

/**
 * An administrator accepts a pending payment: from now on it is a payment like any other (the same
 * checks apply, the money is deposited & it counts as paid) & it is dated the day it was accepted
 */
func AcceptDeposit(ctx context.Context, executor *models.User, loanID uuid.UUID, paymentID uuid.UUID, depositID uuid.UUID) ([]*controller.LoanPaymentPreview, error) {
	return payPayment(ctx, executor, loanID, paymentID, paymentRequest{deposit: &depositID})
}

/**
 * An administrator rejects a pending payment: it stays registered but never counts as paid
 */
func RejectDeposit(ctx context.Context, loanID uuid.UUID, paymentID uuid.UUID, depositID uuid.UUID) ([]*controller.LoanPaymentPreview, error) {
	tx, err := database.GetPool().Begin(ctx)

	if err != nil {
		return nil, err
	}

	defer tx.Rollback(ctx)

	if _, err = lockDeposit(ctx, tx, loanID, paymentID, depositID); err != nil {
		return nil, err
	}

	if _, err = tx.Exec(ctx, repository.LnQryRejectDeposit, depositID); err != nil {
		return nil, err
	}

	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}

	return GetPayments(ctx, loanID)
}

/**
 * Locks a pending payment of a payment of a loan & returns its amount in cents
 */
func lockDeposit(ctx context.Context, tx pgx.Tx, loanID uuid.UUID, paymentID uuid.UUID, depositID uuid.UUID) (int64, error) {
	var (
		amount int64
		status string
	)

	if err := tx.QueryRow(ctx, repository.LnQryLockDeposit, depositID, paymentID, loanID).Scan(&amount, &status); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, repository.LnErrNotFound
		}

		return 0, err
	}

	if status != repository.LnDepositPending {
		return 0, repository.LnErrDepositAnswered
	}

	return amount, nil
}

/**
 * What is done to a payment of a loan: a new payment (amount & its receipt), a new one that stays pending
 * until it is answered (a borrower reported it) or the acceptance of a pending one (deposit)
 */
type paymentRequest struct {
	amount  float64
	receipt *Receipt
	pending bool
	deposit *uuid.UUID
}

func payPayment(ctx context.Context, executor *models.User, loanID uuid.UUID, paymentID uuid.UUID, request paymentRequest) ([]*controller.LoanPaymentPreview, error) {
	var cents int64

	if request.deposit == nil {
		var ok bool

		if cents, ok = toCents(request.amount); !ok || cents <= 0 {
			return nil, repository.LnErrPaymentAmount
		}
	}

	tx, err := database.GetPool().Begin(ctx)

	if err != nil {
		return nil, err
	}

	defer tx.Rollback(ctx)

	// always in this order: the extras first & the loan after it
	if _, err = tx.Exec(ctx, repository.LnQryLockExtras); err != nil {
		return nil, err
	}

	owner, err := lockActive(ctx, tx, loanID)

	if err != nil {
		return nil, err
	}

	loanAmount, rateValue := owner.amount, owner.rate

	// a pending payment is paid with what its borrower reported
	if request.deposit != nil {
		if cents, err = lockDeposit(ctx, tx, loanID, paymentID, *request.deposit); err != nil {
			return nil, err
		}
	}

	// the debt of the payment includes the mora of the days that have passed
	if err = accrueMora(ctx, tx, &loanID); err != nil {
		return nil, err
	}

	rows, err := loadPayments(ctx, tx, loanID)

	if err != nil {
		return nil, err
	}

	var target *paymentRow

	pending := 0

	for _, row := range rows {
		if row.preview.ID == paymentID {
			target = row
		}

		if row.paid < row.amount {
			pending++
		}
	}

	if target == nil {
		return nil, repository.LnErrNotFound
	}

	if !target.preview.IsNext {
		return nil, repository.LnErrPaymentNotNext
	}

	if cents > target.debt() {
		return nil, repository.LnErrPaymentExceeds
	}

	kind := "regular"

	if target.overdue {
		kind = "late"
	}

	// the receipt is stored after the checks, & removed if anything fails from here
	stored, err := storeReceipt(request.receipt)

	if err != nil {
		return nil, err
	}

	defer stored.discard()

	switch {
	case request.deposit != nil:
		// it counts from the day it is accepted, so the payments keep the order they were applied in
		if _, err = tx.Exec(ctx, repository.LnQryAnswerDeposit, *request.deposit, repository.LnDepositAccepted, kind, time.Now()); err != nil {
			return nil, err
		}
	case request.pending:
		var waiting int

		if err = tx.QueryRow(ctx, repository.LnQryPendingDeposits, paymentID).Scan(&waiting); err != nil {
			return nil, err
		}

		if waiting > 0 {
			return nil, repository.LnErrDepositPending
		}

		// nothing else happens until it is accepted
		if _, err = tx.Exec(ctx, repository.LnQryInsertPaymentDetail, int(cents), kind, time.Now(), paymentID, stored.method(), stored.ticket(), repository.LnDepositPending); err != nil {
			return nil, err
		}

		if err = tx.Commit(ctx); err != nil {
			return nil, err
		}

		stored.keep()

		return GetPayments(ctx, loanID)
	default:
		if _, err = tx.Exec(ctx, repository.LnQryInsertPaymentDetail, int(cents), kind, time.Now(), paymentID, stored.method(), stored.ticket(), repository.LnDepositAccepted); err != nil {
			return nil, err
		}
	}

	total, _ := quote(loanAmount, rateValue, 1)

	base, extra := target.split(cents)

	if err = depositOwner(ctx, tx, executor, owner, loanID, paymentID, base, extra, loanAmount, total); err != nil {
		return nil, err
	}

	if cents == target.debt() {
		if _, err = tx.Exec(ctx, repository.LnQryExecutePayment, paymentID); err != nil {
			return nil, err
		}

		// it was the last payment that wasn't paid
		if pending == 1 {
			if err = finishOwner(ctx, tx, owner, loanID); err != nil {
				return nil, err
			}
		}
	}

	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}

	stored.keep()
	kpis.Touch()

	return GetPayments(ctx, loanID)
}

/**
 * Deposits the money of a payment in the balances of the places that lent the loan: the base part
 * is divided between them (see splitPayment) & the extras go to the general cash balance.
 * The general cash balance is locked first & the investors after it, always in the same
 * order, like when the money of a loan is taken.
 */
func depositPayment(ctx context.Context, tx pgx.Tx, executor *models.User, loanID uuid.UUID, paymentID uuid.UUID, base int64, extra int64, loanAmount int64, total int64) error {
	rows, err := tx.Query(ctx, repository.LnQryLoanLenders, loanID)

	if err != nil {
		return err
	}

	lenders := []lender{}

	for rows.Next() {
		var item lender

		if err = rows.Scan(&item.lent, &item.balanceID, &item.investmentID, &item.userID, &item.percentage, &item.weight); err != nil {
			rows.Close()
			return err
		}

		lenders = append(lenders, item)
	}

	rows.Close()

	if err = rows.Err(); err != nil {
		return err
	}

	// only the base amount is divided between the places that lent the money
	result := paymentSplit{}

	if base > 0 {
		result = splitPayment(base, loanAmount, total, lenders)
	}

	var (
		noOwner   *uuid.UUID
		generalID uuid.UUID
		generalAt int
	)

	if err = tx.QueryRow(ctx, repository.CbQryLockBalance, noOwner).Scan(&generalID, &generalAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return repository.CbErrNotFound
		}

		return err
	}

	deposit := func(balanceID uuid.UUID, investmentID *uuid.UUID, amount int64) error {
		number, err := folio.NextMovement(ctx, tx)

		if err != nil {
			return err
		}

		_, err = tx.Exec(ctx, repository.LnQryInsertDeposit, number, int(amount), balanceID, investmentID, paymentID, executor.ID)

		return err
	}

	now := time.Now()
	generalNext := int64(generalAt) + result.general + result.commission + extra

	if generalNext > int64(repository.CbMaxAmountCents) {
		return repository.CbErrLimit
	}

	if result.general > 0 {
		if err = deposit(generalID, nil, result.general); err != nil {
			return err
		}
	}

	if result.commission > 0 {
		if err = deposit(generalID, nil, result.commission); err != nil {
			return err
		}
	}

	// what is paid over the base amount (mora & visits) goes directly to the general cash balance
	if extra > 0 {
		if err = deposit(generalID, nil, extra); err != nil {
			return err
		}
	}

	if _, err = tx.Exec(ctx, repository.CbQryUpdateBalance, int(generalNext), now, generalID); err != nil {
		return err
	}

	// the balances of the investors, locked in order of their id
	received := map[uuid.UUID]int64{}
	order := []uuid.UUID{}

	for _, item := range result.investments {
		if _, exists := received[item.balanceID]; !exists {
			order = append(order, item.balanceID)
		}

		received[item.balanceID] += item.amount
	}

	owners := map[uuid.UUID]uuid.UUID{}

	for _, item := range lenders {
		if item.userID != nil {
			owners[item.balanceID] = *item.userID
		}
	}

	slices.SortFunc(order, func(a, b uuid.UUID) int { return strings.Compare(owners[a].String(), owners[b].String()) })

	for _, balanceID := range order {
		var (
			lockedID uuid.UUID
			current  int
			owner    = owners[balanceID]
		)

		if err = tx.QueryRow(ctx, repository.CbQryLockBalance, &owner).Scan(&lockedID, &current); err != nil {
			return err
		}

		next := int64(current) + received[balanceID]

		if next > int64(repository.CbMaxAmountCents) {
			return repository.CbErrLimit
		}

		for _, item := range result.investments {
			if item.balanceID != balanceID || item.amount <= 0 {
				continue
			}

			investmentID := item.investmentID

			if err = deposit(balanceID, &investmentID, item.amount); err != nil {
				return err
			}

			if _, err = tx.Exec(ctx, repository.LnQryReturnInvestment, int(item.amount), int(item.reward), now, investmentID); err != nil {
				return err
			}
		}

		if _, err = tx.Exec(ctx, repository.CbQryUpdateBalance, int(next), now, balanceID); err != nil {
			return err
		}
	}

	return nil
}

/**
 * Page of the payments made to one payment of a loan (oldest first) with the sum of all of them
 */
func GetPaymentDeposits(ctx context.Context, loanID uuid.UUID, paymentID uuid.UUID, page int, size int) (*controller.LoanDepositsPagePreview, error) {
	pool := database.GetPool()

	if err := pool.QueryRow(ctx, repository.LnQryPaymentOfLoan, paymentID, loanID).Scan(new(int)); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.LnErrNotFound
		}

		return nil, err
	}

	var sum int64

	result := &controller.LoanDepositsPagePreview{Items: []*controller.LoanDepositPreview{}, Page: page, Size: size}

	if err := pool.QueryRow(ctx, repository.LnQryDepositsTotal, paymentID).Scan(&result.Total, &sum); err != nil {
		return nil, err
	}

	result.Sum = float64(sum) / 100

	rows, err := pool.Query(ctx, repository.LnQryDeposits, paymentID, size, (page-1)*size)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	for rows.Next() {
		var amount int64

		item := &controller.LoanDepositPreview{}

		if err = rows.Scan(&item.ID, &item.Date, &item.Type, &amount, &item.Payment, &item.HasTicket, &item.Status); err != nil {
			return nil, err
		}

		item.Amount = float64(amount) / 100
		result.Items = append(result.Items, item)
	}

	return result, rows.Err()
}

/**
 * Generates the mora that is missing in the payments that are late (see LnQryAccrueMora):
 * one for every cycle of delay (a week, two on biweekly loans) over the original amount of the payment, which makes the
 * amount of the payment grow. Without the setting of the mora nothing is generated.
 */
func accrueMora(ctx context.Context, tx pgx.Tx, loanID *uuid.UUID) error {
	mora, err := activeSetting(ctx, tx, "mora")

	if err != nil {
		if errors.Is(err, repository.LnErrRateNotFound) {
			return nil
		}

		return err
	}

	_, err = tx.Exec(ctx, repository.LnQryAccrueMora, loanID, mora.id, mora.value)

	return err
}

/**
 * Same as accrueMora in its own transaction, for one loan or for all of them (nil). The
 * lock makes concurrent requests wait, so a cycle of mora is never generated twice.
 */
func RefreshMora(ctx context.Context, loanID *uuid.UUID) error {
	tx, err := database.GetPool().Begin(ctx)

	if err != nil {
		return err
	}

	defer tx.Rollback(ctx)

	if _, err = tx.Exec(ctx, repository.LnQryLockExtras); err != nil {
		return err
	}

	if err = accrueMora(ctx, tx, loanID); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

/**
 * Registers a visit to a payment as an extra (its price is fixed in the settings), which
 * adds it to what the payment costs. Only the current payment can have one: the first that
 * isn't paid in full (the next one when the current was already paid). Returns the payments updated.
 */
func AddVisit(ctx context.Context, loanID uuid.UUID, paymentID uuid.UUID) ([]*controller.LoanPaymentPreview, error) {
	tx, err := database.GetPool().Begin(ctx)

	if err != nil {
		return nil, err
	}

	defer tx.Rollback(ctx)

	if _, err = tx.Exec(ctx, repository.LnQryLockExtras); err != nil {
		return nil, err
	}

	owner, err := lockActive(ctx, tx, loanID)

	if err != nil {
		return nil, err
	}

	// the payments of an agreement only have what the agreement says, no extras
	if owner.agreement {
		return nil, repository.AgErrVisit
	}

	if err = accrueMora(ctx, tx, &loanID); err != nil {
		return nil, err
	}

	rows, err := loadPayments(ctx, tx, loanID)

	if err != nil {
		return nil, err
	}

	var target *paymentRow

	for _, row := range rows {
		if row.preview.ID == paymentID {
			target = row
		}
	}

	if target == nil {
		return nil, repository.LnErrNotFound
	}

	if !target.preview.IsNext {
		return nil, repository.LnErrVisitNotCurrent
	}

	visit, err := activeSetting(ctx, tx, "visit")

	if err != nil {
		if errors.Is(err, repository.LnErrRateNotFound) {
			return nil, repository.LnErrExtraSetting
		}

		return nil, err
	}

	// the price of a visit is stored in cents
	if _, err = tx.Exec(ctx, repository.LnQryInsertExtra, int(visit.value), "visit", visit.id, paymentID); err != nil {
		return nil, err
	}

	if _, err = tx.Exec(ctx, repository.LnQryAddToPayment, int(visit.value), paymentID); err != nil {
		return nil, err
	}

	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}

	kpis.Touch()

	return GetPayments(ctx, loanID)
}

/**
 * What a payment is made of: its original amount plus the extras (mora & visits) with how
 * many there are & what each one costs
 */
func GetBreakdown(ctx context.Context, loanID uuid.UUID, paymentID uuid.UUID) (*controller.LoanBreakdownPreview, error) {
	pool := database.GetPool()

	if err := RefreshMora(ctx, &loanID); err != nil {
		return nil, err
	}

	var base int64

	if err := pool.QueryRow(ctx, repository.LnQryBreakdownBase, paymentID, loanID).Scan(&base); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.LnErrNotFound
		}

		return nil, err
	}

	result := &controller.LoanBreakdownPreview{Base: float64(base) / 100}
	total := base

	rows, err := pool.Query(ctx, repository.LnQryBreakdownExtras, paymentID)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	for rows.Next() {
		var (
			concept  string
			quantity int
			sum      int64
			lowest   int64
			highest  int64
		)

		if err = rows.Scan(&concept, &quantity, &sum, &lowest, &highest); err != nil {
			return nil, err
		}

		extra := &controller.LoanExtraPreview{Quantity: quantity, Total: float64(sum) / 100}

		if lowest == highest {
			unit := float64(lowest) / 100
			extra.Unit = &unit
		}

		if concept == "mora" {
			result.Mora = extra
		} else {
			result.Visits = extra
		}

		total += sum
	}

	result.Total = float64(total) / 100

	return result, rows.Err()
}

/**
 * Pays any part of what the loan owes, in one transaction (see planLoanPayment): the current
 * payment is paid first & what is left goes to the last payments as capital. Every part is
 * saved as a payment detail with its own deposits, like a payment made to that payment; the
 * payments paid in full are executed & the loan is finished when nothing is owed anymore.
 * Returns the payments of the loan updated.
 */
func PayLoan(ctx context.Context, executor *models.User, loanID uuid.UUID, amount float64, receipt *Receipt) ([]*controller.LoanPaymentPreview, error) {
	cents, ok := toCents(amount)

	if !ok || cents <= 0 {
		return nil, repository.LnErrPaymentAmount
	}

	tx, err := database.GetPool().Begin(ctx)

	if err != nil {
		return nil, err
	}

	defer tx.Rollback(ctx)

	if _, err = tx.Exec(ctx, repository.LnQryLockExtras); err != nil {
		return nil, err
	}

	owner, err := lockActive(ctx, tx, loanID)

	if err != nil {
		return nil, err
	}

	loanAmount, rateValue := owner.amount, owner.rate

	if err = accrueMora(ctx, tx, &loanID); err != nil {
		return nil, err
	}

	rows, err := loadPayments(ctx, tx, loanID)

	if err != nil {
		return nil, err
	}

	// the payments that aren't paid in full, in order: the first one is the current payment
	owed := []*paymentRow{}
	debts := []int64{}

	var total int64

	for _, row := range rows {
		if row.paid < row.amount {
			owed = append(owed, row)
			debts = append(debts, row.debt())
			total += row.debt()
		}
	}

	if len(owed) == 0 {
		return nil, repository.LnErrNotActive
	}

	if cents > total {
		return nil, repository.LnErrLoanExceeds
	}

	stored, err := storeReceipt(receipt)

	if err != nil {
		return nil, err
	}

	defer stored.discard()

	loanTotal, _ := quote(loanAmount, rateValue, 1)
	now := time.Now()
	paidInFull := 0

	for _, item := range planLoanPayment(cents, debts, owed[0].overdue) {
		target := owed[item.position]

		if _, err = tx.Exec(ctx, repository.LnQryInsertPaymentDetail, int(item.amount), item.kind, now, target.preview.ID, stored.method(), stored.ticket(), repository.LnDepositAccepted); err != nil {
			return nil, err
		}

		base, extra := target.split(item.amount)

		if err = depositOwner(ctx, tx, executor, owner, loanID, target.preview.ID, base, extra, loanAmount, loanTotal); err != nil {
			return nil, err
		}

		if item.amount == target.debt() {
			paidInFull++

			if _, err = tx.Exec(ctx, repository.LnQryExecutePayment, target.preview.ID); err != nil {
				return nil, err
			}
		}
	}

	// nothing is owed anymore
	if paidInFull == len(owed) {
		if err = finishOwner(ctx, tx, owner, loanID); err != nil {
			return nil, err
		}
	}

	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}

	stored.keep()
	kpis.Touch()

	return GetPayments(ctx, loanID)
}

/**
 * Whether the loan belongs to the borrower (it is the user that requested it)
 */
func IsOwnedBy(ctx context.Context, loanID uuid.UUID, userID uuid.UUID) (bool, error) {
	err := database.GetPool().QueryRow(ctx, repository.LnQryOwnedBy, loanID, userID).Scan(new(int))

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}

		return false, err
	}

	return true, nil
}

/**
 * Panel of a borrower: debt, remaining payments, active loans & next payment. The mora of the
 * payments that are late is generated first, so the debt is up to date.
 */
func GetBorrowerSummary(ctx context.Context, userID uuid.UUID) (*controller.BorrowerSummaryPreview, error) {
	if err := RefreshMora(ctx, nil); err != nil {
		return nil, err
	}

	pool := database.GetPool()
	summary := &controller.BorrowerSummaryPreview{}

	var debt int64

	if err := pool.QueryRow(ctx, repository.LnQryBorrowerActiveLoans, userID).Scan(&summary.ActiveLoans); err != nil {
		return nil, err
	}

	if err := pool.QueryRow(ctx, repository.LnQryBorrowerDebts, userID).Scan(&summary.RemainingPayments, &debt); err != nil {
		return nil, err
	}

	summary.TotalDebt = float64(debt) / 100

	var (
		owed     int64
		date     time.Time
		loanType string
	)

	err := pool.QueryRow(ctx, repository.LnQryBorrowerNextPayment, userID).Scan(&owed, &date, &loanType)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return summary, nil
		}

		return nil, err
	}

	next := &controller.NextPaymentPreview{Amount: float64(owed) / 100, ExpectedDate: controller.Day(date), PayDayType: loanType}

	if loanType == repository.LnTypeMonthly {
		next.PayDay = date.Day()
	} else {
		// 1 Monday ... 7 Sunday
		next.PayDay = int(date.Weekday()+6)%7 + 1
	}

	summary.NextPayment = next

	return summary, nil
}

/**
 * Calendar of payments: the active loans grouped by the weekday of their current payment
 * (every day of the week is in the result, with its loans ordered by borrower). The mora of the
 * payments that are late is generated first, so what they owe is up to date.
 */
func GetCalendar(ctx context.Context) ([]*controller.CalendarDayPreview, error) {
	if err := RefreshMora(ctx, nil); err != nil {
		return nil, err
	}

	rows, err := database.GetPool().Query(ctx, repository.LnQryCalendar)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	days := make([]*controller.CalendarDayPreview, 7)

	for i := range days {
		days[i] = &controller.CalendarDayPreview{Weekday: i + 1, Items: []*controller.CalendarItemPreview{}}
	}

	for rows.Next() {
		var amount, total int64

		item := &controller.CalendarItemPreview{}

		err = rows.Scan(
			&item.LoanID,
			&item.Folio,
			&item.PayDayType,
			&item.Borrower,
			&item.BorrowerPhone,
			&item.Guarantor,
			&item.GuarantorPhone,
			&item.ExpectedDate,
			&amount,
			&total,
			&item.Overdue,
		)

		if err != nil {
			return nil, err
		}

		item.Folio = strings.TrimSpace(item.Folio)
		item.Amount = float64(amount) / 100
		item.TotalDebt = float64(total) / 100

		// 1 Monday ... 7 Sunday
		weekday := int(item.ExpectedDate.Time().Weekday()+6)%7 + 1

		if item.PayDayType == repository.LnTypeMonthly {
			item.PayDay = item.ExpectedDate.Time().Day()
		} else {
			item.PayDay = weekday
		}

		days[weekday-1].Items = append(days[weekday-1].Items, item)
	}

	return days, rows.Err()
}

/**
 * The loan or the agreement a payment belongs to, locked: their ids never repeat. For a loan it has
 * what it lent & its rate (to divide the payments between its lenders), an agreement has neither.
 */
type activeOwner struct {
	agreement bool
	amount    int64
	rate      int64
}

func lockActive(ctx context.Context, tx pgx.Tx, id uuid.UUID) (*activeOwner, error) {
	owner := &activeOwner{}

	err := tx.QueryRow(ctx, repository.LnQryLockActive, id).Scan(new(uuid.UUID), &owner.amount, &owner.rate)

	if err == nil {
		return owner, nil
	}

	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	if err = tx.QueryRow(ctx, repository.AgQryLockActive, id).Scan(new(uuid.UUID)); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.LnErrNotActive
		}

		return nil, err
	}

	owner.agreement = true

	return owner, nil
}

/**
 * Deposits the money of a payment: a loan divides it between its lenders & its extras go to the general
 * cash balance, an agreement sends everything to the general cash balance
 */
func depositOwner(ctx context.Context, tx pgx.Tx, executor *models.User, owner *activeOwner, loanID uuid.UUID, paymentID uuid.UUID, base int64, extra int64, loanAmount int64, total int64) error {
	if !owner.agreement {
		return depositPayment(ctx, tx, executor, loanID, paymentID, base, extra, loanAmount, total)
	}

	var (
		noOwner   *uuid.UUID
		generalID uuid.UUID
		generalAt int
	)

	if err := tx.QueryRow(ctx, repository.CbQryLockBalance, noOwner).Scan(&generalID, &generalAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return repository.CbErrNotFound
		}

		return err
	}

	amount := base + extra
	next := int64(generalAt) + amount

	if next > int64(repository.CbMaxAmountCents) {
		return repository.CbErrLimit
	}

	number, err := folio.NextMovement(ctx, tx)

	if err != nil {
		return err
	}

	if _, err = tx.Exec(ctx, repository.LnQryInsertDeposit, number, int(amount), generalID, nil, paymentID, executor.ID); err != nil {
		return err
	}

	_, err = tx.Exec(ctx, repository.CbQryUpdateBalance, int(next), time.Now(), generalID)

	return err
}

// marks the loan or the agreement as finished
func finishOwner(ctx context.Context, tx pgx.Tx, owner *activeOwner, id uuid.UUID) error {
	query := repository.LnQryFinish

	if owner.agreement {
		query = repository.AgQryFinish
	}

	_, err := tx.Exec(ctx, query, id)

	return err
}

/**
 * Detail of an agreement, same shape as the one of a loan: its debt is what it was started with, its total
 * what its payments add up to & what was paid is split into debt & interest in the same proportion as the
 * total. It has no lenders (everything goes to the general cash balance) & lists the loans it was made of.
 */
func getAgreementByID(ctx context.Context, id uuid.UUID) (*controller.LoanDetailPreview, error) {
	pool := database.GetPool()

	var amount, total, rateValue int64

	detail := &controller.LoanDetailPreview{
		Kind:           "agreement",
		Type:           repository.LnTypeWeekly,
		Status:         &controller.LoanStatusPreview{},
		Borrower:       &controller.LoanBorrowerDetailPreview{},
		Investors:      []*controller.LoanLenderPreview{},
		AgreementLoans: []*controller.AgreementLoanRefPreview{},
	}

	err := pool.QueryRow(ctx, repository.AgQryGetByID, id).Scan(
		&detail.ID,
		&detail.Folio,
		&detail.Status.Slug,
		&amount,
		&total,
		&rateValue,
		&detail.NoPayments,
		&detail.RequestDate,
		&detail.Borrower.ID,
		&detail.Borrower.Fullname,
		&detail.Borrower.Username,
		&detail.Borrower.PhoneNumber,
		&detail.Borrower.CURP,
		&detail.Borrower.Address,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.LnErrNotFound
		}

		return nil, err
	}

	// an agreement starts approved
	detail.ResolutionDate = &detail.RequestDate
	detail.Folio = strings.TrimSpace(detail.Folio)
	detail.Status.Title = repository.LnStatusTitles[detail.Status.Slug]
	detail.Borrower.CURP = trimmedPtr(detail.Borrower.CURP)
	detail.Rate = float64(rateValue) / 1000
	detail.Amount = float64(amount) / 100
	detail.Total = float64(total) / 100

	var paid int64

	if err = pool.QueryRow(ctx, repository.LnQryPaid, id).Scan(&detail.FulfilledPayments, &paid); err != nil {
		return nil, err
	}

	capital := proportion(paid, amount, total)

	detail.PaidCapital = float64(capital) / 100
	detail.PaidInterest = float64(paid-capital) / 100
	detail.Current = float64(paid) / 100

	rows, err := pool.Query(ctx, repository.AgQryLoansOf, id)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	for rows.Next() {
		var debt int64

		item := &controller.AgreementLoanRefPreview{}

		if err = rows.Scan(&item.ID, &item.Folio, &debt); err != nil {
			return nil, err
		}

		item.Folio = strings.TrimSpace(item.Folio)
		item.Debt = float64(debt) / 100
		detail.AgreementLoans = append(detail.AgreementLoans, item)
	}

	return detail, rows.Err()
}
