package repository

import (
	"errors"

	"motiva-erp/backend/src/interfaces/models"
)

const (
	LnFolioPrefix string = "LN"

	// how a loan was handed to the borrower & the folder (inside the uploads one) of the images of its receipts
	// status of a payment a borrower reports: it counts as paid only when it is accepted ("aproved")
	LnDepositAccepted string = "aproved"
	LnDepositPending  string = "pending"
	LnDepositRejected string = "rejected"

	LnPaymentCash     string = "cash"
	LnPaymentTransfer string = "transfer"
	LnTicketsDir      string = "tickets"

	// the loan row locked, with its status & what was registered
	LnQryLockTicket string = `--sql
		SELECT
			status.slug,
			loans.payment IS NOT NULL
		FROM loans
		INNER JOIN status ON loans.status_id = status.id
		WHERE loans.id = $1
		FOR UPDATE OF loans
	`
	LnQrySetTicket string = `--sql
		UPDATE loans
		SET
			payment = $2::loan_payment_method,
			ticket = $3
		WHERE id = $1
	`
	// how the payment was registered (null until then) & the name of the image
	LnQryGetTicket string = `--sql
		SELECT
			loans.payment::text,
			loans.ticket
		FROM loans
		WHERE loans.id = $1
	`
	LnQryRowsPayment string = `--sql
		SELECT
			loans.id,
			loans.payment::text
		FROM loans
		WHERE
			loans.id = ANY($1) AND
			loans.payment IS NOT NULL
	`

	LnTypeWeekly   string = "weekly"
	LnTypeBiweekly string = "biweekly"
	LnTypeMonthly  string = "monthly"

	LnMaxBiweeklyPayments int = 8
	LnMaxMonthlyPayments  int = 3
	LnMaxWeeklyPayments   int = 13

	// the most investors one loan can take money from
	LnMaxInvestors int = 100

	LnI18nKeyBorrowerInvalid  models.I18nKey = "LOAN_BORROWER_INVALID"
	LnI18nKeyPaymentsInvalid  models.I18nKey = "LOAN_PAYMENTS_INVALID"
	LnI18nKeyRateNotFound     models.I18nKey = "LOAN_RATE_NOT_FOUND"
	LnI18nKeyAmountTooLarge   models.I18nKey = "LOAN_AMOUNT_TOO_LARGE"
	LnI18nKeyFundsMismatch    models.I18nKey = "LOAN_FUNDS_MISMATCH"
	LnI18nKeyFundsInsufficent models.I18nKey = "LOAN_FUNDS_INSUFFICIENT"
	LnI18nKeyNotPending       models.I18nKey = "LOAN_NOT_PENDING"
	LnI18nKeyNotCancellable   models.I18nKey = "LOAN_NOT_CANCELLABLE"
	LnI18nKeyNotRequested     models.I18nKey = "LOAN_NOT_REQUESTED"
	LnI18nKeyRequestExists    models.I18nKey = "LOAN_REQUEST_EXISTS"
	LnI18nKeyNotActive        models.I18nKey = "LOAN_NOT_ACTIVE"
	LnI18nKeyPaymentAmount    models.I18nKey = "LOAN_PAYMENT_AMOUNT"
	LnI18nKeyPaymentNotNext   models.I18nKey = "LOAN_PAYMENT_NOT_NEXT"
	LnI18nKeyPaymentExceeds   models.I18nKey = "LOAN_PAYMENT_EXCEEDS"
	LnI18nKeyLoanExceeds      models.I18nKey = "LOAN_DEBT_EXCEEDS"
	LnI18nKeyVisitNotCurrent  models.I18nKey = "LOAN_VISIT_NOT_CURRENT"
	LnI18nKeyExtraSetting     models.I18nKey = "LOAN_EXTRA_SETTING"
	LnI18nKeyDepositPending   models.I18nKey = "LOAN_DEPOSIT_PENDING"
	LnI18nKeyDepositAnswered  models.I18nKey = "LOAN_DEPOSIT_ANSWERED"
	LnI18nKeyTicketExists     models.I18nKey = "LOAN_TICKET_EXISTS"
	LnI18nKeyTicketStatus     models.I18nKey = "LOAN_TICKET_STATUS"
	LnI18nKeyTicketNotImage   models.I18nKey = "LOAN_TICKET_NOT_IMAGE"
	LnI18nKeyTicketTooLarge   models.I18nKey = "LOAN_TICKET_TOO_LARGE"
	LnI18nKeyTicketUnexpected models.I18nKey = "LOAN_TICKET_UNEXPECTED_FILE"

	LnQryNextFolio string = `--sql
		SELECT nextval('loans_folio_seq')
	`

	// the borrower must be an active borrower
	LnQryActiveBorrower string = `--sql
		SELECT 1
		FROM users
		INNER JOIN status ON users.status_id = status.id
		WHERE
			users.id = $1 AND
			users.profile = 'borrower' AND
			status.slug = 'active'
	`

	// active setting of a slug: its id & its stored value (percentage x1000)
	LnQryActiveSetting string = `--sql
		SELECT
			settings.id,
			settings.value
		FROM settings
		INNER JOIN status ON settings.status_id = status.id
		WHERE
			settings.slug = $1 AND
			status.slug = 'active'
	`

	// stored value of a setting even when it isn't active anymore
	LnQrySettingByID string = `--sql
		SELECT settings.value
		FROM settings
		WHERE settings.id = $1
	`

	// a pending loan keeps its folio & request date
	LnQryUpdate string = `--sql
		UPDATE loans
		SET
			amount = $2,
			type = $3::loan_type,
			no_payments = $4,
			rate_settings_id = $5,
			request_user_id = $6
		WHERE id = $1
	`

	// the borrower is the user that requests the loan, the one that approves it is the resolver
	LnQryInsert string = `--sql
		INSERT INTO loans (
			folio,
			request_date,
			amount,
			type,
			no_payments,
			rate_settings_id,
			request_user_id
		) VALUES (
			$1, $2, $3, $4::loan_type, $5, $6, $7
		)
		RETURNING id
	`

	// a loan asked for on the website
	LnQryInsertRequest string = `--sql
		INSERT INTO loans (
			folio,
			request_date,
			amount,
			type,
			no_payments,
			rate_settings_id,
			request_user_id,
			status_id
		) VALUES (
			$1, $2, $3, $4::loan_type, $5, $6, $7, (SELECT id FROM status WHERE slug = 'requested')
		)
	`

	// approved loan that wasn't handed over & has no payments (the rejected ones don't count)
	lnCancellable string = `--sql
		status.slug = 'active' AND
		loans.payment IS NULL AND
		NOT EXISTS (
			SELECT 1
			FROM payments
			INNER JOIN payment_details ON payment_details.payment_id = payments.id
			INNER JOIN status AS detail_status ON payment_details.status_id = detail_status.id
			WHERE
				payments.loan_id = loans.id AND
				detail_status.slug <> 'rejected'
		)
	`
	LnQryRowsCancellable string = `--sql
		SELECT loans.id
		FROM loans
		INNER JOIN status ON loans.status_id = status.id
		WHERE
			loans.id = ANY($1::uuid[]) AND
	` + lnCancellable
	LnQryLockCancellable string = `--sql
		SELECT loans.id
		FROM loans
		INNER JOIN status ON loans.status_id = status.id
		WHERE
			loans.id = $1 AND
	` + lnCancellable + `
		FOR UPDATE OF loans
	`
	// what every place lent, the general cash first (the order the balances are always locked in)
	LnQryLentBy string = `--sql
		SELECT
			loan_details.amount,
			cash_balances.id,
			cash_balances.user_id,
			loan_details.cash_balance_detail_id,
			COALESCE(status.slug = 'active', FALSE)
		FROM loan_details
		INNER JOIN cash_balances ON loan_details.cash_balance_id = cash_balances.id
		LEFT JOIN cash_balance_details ON loan_details.cash_balance_detail_id = cash_balance_details.id
		LEFT JOIN status ON cash_balance_details.status_id = status.id
		WHERE loan_details.loan_id = $1
		ORDER BY cash_balances.user_id ASC NULLS FIRST, loan_details.id ASC
	`
	// money of a cancelled loan that goes back where it came from
	LnQryInsertReturn string = `--sql
		INSERT INTO movements (
			folio,
			amount,
			type,
			cash_balance_id,
			cash_balance_detail_id,
			recipient_loan_id,
			user_id
		) VALUES (
			$1, $2, 'deposit'::movement_type, $3, $4, $5, $6
		)
	`
	LnQryReturnToInvestment string = `--sql
		UPDATE cash_balance_details
		SET
			current_amount = current_amount + $1,
			last_update = $2
		WHERE id = $3
	`
	LnQryCancel string = `--sql
		UPDATE loans
		SET status_id = (SELECT id FROM status WHERE slug = 'cancelled')
		WHERE id = $1
	`
	LnQryReject string = `--sql
		UPDATE loans
		SET
			status_id = (SELECT id FROM status WHERE slug = 'rejected'),
			resolution_date = $2,
			resolution_user_id = $3
		WHERE id = $1
	`
	LnQryCancelPayments string = `--sql
		UPDATE payments
		SET status_id = (SELECT id FROM status WHERE slug = 'cancelled')
		WHERE loan_id = $1
	`

	// the loan is locked so it can't be approved twice at the same time
	LnQryLockPending string = `--sql
		SELECT
			loans.id,
			loans.folio,
			loans.amount,
			loans.type::text,
			loans.no_payments,
			loans.rate_settings_id,
			status.slug,
			loans.request_user_id
		FROM loans
		INNER JOIN status ON loans.status_id = status.id
		WHERE
			loans.id = $1 AND
			status.slug IN ('pending', 'requested')
		FOR UPDATE OF loans
	`

	LnQryActivate string = `--sql
		UPDATE loans
		SET
			status_id = (SELECT id FROM status WHERE slug = 'active'),
			resolution_date = $2,
			resolution_user_id = $3
		WHERE id = $1
	`

	// the payments of a loan, pending by default
	LnQryInsertPayments string = `--sql
		INSERT INTO payments (amount, original_amount, expected_payment_date, loan_id)
		SELECT item.amount, item.amount, item.expected, $3
		FROM unnest($1::integer[], $2::timestamp[]) AS item(amount, expected)
	`

	LnQryInsertDetail string = `--sql
		INSERT INTO loan_details (
			amount,
			percentage_settings_id,
			cash_balance_detail_id,
			cash_balance_id,
			loan_id
		) VALUES (
			$1, $2, $3, $4, $5
		)
	`

	// movement of money that leaves a balance to fund a loan
	LnQryInsertMovement string = `--sql
		INSERT INTO movements (
			folio,
			amount,
			type,
			cash_balance_id,
			cash_balance_detail_id,
			recipient_loan_id,
			user_id
		) VALUES (
			$1, $2, 'withdrawal'::movement_type, $3, $4, $5, $6
		)
	`

	// the money an investment gives to a loan leaves it
	LnQryUpdateInvestment string = `--sql
		UPDATE cash_balance_details
		SET
			current_amount = current_amount - $1,
			last_update = $2
		WHERE id = $3
	`

	// an investor that can lend: active investor with an active balance
	LnQryLockInvestorBalance string = `--sql
		SELECT
			cash_balances.id,
			cash_balances.amount
		FROM cash_balances
		INNER JOIN status AS balance_status ON cash_balances.status_id = balance_status.id
		INNER JOIN users ON cash_balances.user_id = users.id
		INNER JOIN status AS user_status ON users.status_id = user_status.id
		WHERE
			cash_balances.user_id = $1 AND
			balance_status.slug = 'active' AND
			users.profile = 'investor' AND
			user_status.slug = 'active'
		FOR UPDATE OF cash_balances
	`

	// Investments of an investor a loan can take money from: active, not in a pending
	// cancellation request & closing after the last payment of the loan (if they close
	// before it isn't known if the investor renews them). Free money is what they hold
	// minus the reward, which belongs to the investor. The longest terms go first.
	LnQryEligibleInvestments string = `--sql
		SELECT
			cash_balance_details.id,
			cash_balance_details.current_amount - cash_balance_details.current_reward
		FROM cash_balance_details
		INNER JOIN status ON cash_balance_details.status_id = status.id
		INNER JOIN cash_balance_cycles ON cash_balance_details.cash_balance_cycle_id = cash_balance_cycles.id
		WHERE
			cash_balance_details.cash_balance_id = $1 AND
			status.slug = 'active' AND
			cash_balance_details.closed_at >= $2 AND
			cash_balance_details.current_amount - cash_balance_details.current_reward > 0 AND
			NOT EXISTS (
				SELECT 1
				FROM cancel_request_details
				INNER JOIN cancel_request ON cancel_request_details.cancel_request_id = cancel_request.id
				INNER JOIN status AS request_status ON cancel_request.status_id = request_status.id
				WHERE
					cancel_request_details.cash_balance_detail_id = cash_balance_details.id AND
					request_status.slug = 'pending'
			)
		ORDER BY
			cash_balance_cycles.reward_cycle DESC,
			cash_balance_details.closed_at DESC,
			cash_balance_details.id ASC
		FOR UPDATE OF cash_balance_details
	`

	// investors with money they can lend to a loan that ends on $1
	LnQryFundsInvestors string = `--sql
		SELECT
			users.id,
			users.fullname,
			SUM(cash_balance_details.current_amount - cash_balance_details.current_reward)::bigint
		FROM cash_balance_details
		INNER JOIN status AS detail_status ON cash_balance_details.status_id = detail_status.id
		INNER JOIN cash_balances ON cash_balance_details.cash_balance_id = cash_balances.id
		INNER JOIN status AS balance_status ON cash_balances.status_id = balance_status.id
		INNER JOIN users ON cash_balances.user_id = users.id
		INNER JOIN status AS user_status ON users.status_id = user_status.id
		WHERE
			detail_status.slug = 'active' AND
			balance_status.slug = 'active' AND
			user_status.slug = 'active' AND
			users.profile = 'investor' AND
			cash_balance_details.closed_at >= $1 AND
			cash_balance_details.current_amount - cash_balance_details.current_reward > 0 AND
			NOT EXISTS (
				SELECT 1
				FROM cancel_request_details
				INNER JOIN cancel_request ON cancel_request_details.cancel_request_id = cancel_request.id
				INNER JOIN status AS request_status ON cancel_request.status_id = request_status.id
				WHERE
					cancel_request_details.cash_balance_detail_id = cash_balance_details.id AND
					request_status.slug = 'pending'
			)
		GROUP BY users.id, users.fullname
		ORDER BY users.fullname ASC, users.id ASC
	`
)

// Rows of the loans table: the loans & the agreements together, so the same filters & order apply to both. The state
// shown is derived: an active loan or agreement with a payment already due & not paid in full is expired. The total is
// the amount with the interest applied once (same math as the creation) for a loan & what its payments add up to for
// an agreement. The settlement date is the last expected payment.
const lnEntries string = `--sql
	WITH entries AS (
		SELECT
			'loan'::text AS kind,
			loans.id,
			loans.folio,
			loans.request_user_id AS user_id,
			loans.request_date AS created,
			loans.amount,
			loans.type::text AS type,
			loans.no_payments,
			COALESCE(settings.value, 0) AS rate,
			CASE
				WHEN status.slug = 'active' AND EXISTS (
					SELECT 1
					FROM payments
					WHERE
						payments.loan_id = loans.id AND
						payments.expected_payment_date::date < CURRENT_DATE AND
						COALESCE((SELECT SUM(payment_details.amount) FROM payment_details WHERE payment_details.status_id = '052c0113-4293-4619-880a-f158aecdd476' AND payment_details.payment_id = payments.id), 0) < payments.amount
				) THEN 'expired'
				ELSE status.slug
			END AS slug,
			((loans.amount::bigint * (100000 + COALESCE(settings.value, 0)) + 50000) / 100000) AS total
		FROM loans
		INNER JOIN status ON loans.status_id = status.id
		LEFT JOIN settings ON loans.rate_settings_id = settings.id

		UNION ALL

		SELECT
			'agreement'::text,
			agreements.id,
			agreements.folio,
			agreements.user_id,
			agreements.created_at,
			agreements.base_amount,
			'weekly'::text,
			agreements.weeks,
			COALESCE(settings.value, 0),
			CASE
				WHEN status.slug = 'active' AND EXISTS (
					SELECT 1
					FROM payments
					WHERE
						payments.agreement_id = agreements.id AND
						payments.expected_payment_date::date < CURRENT_DATE AND
						COALESCE((SELECT SUM(payment_details.amount) FROM payment_details WHERE payment_details.status_id = '052c0113-4293-4619-880a-f158aecdd476' AND payment_details.payment_id = payments.id), 0) < payments.amount
				) THEN 'expired'
				ELSE status.slug
			END,
			(SELECT COALESCE(SUM(payments.amount), 0) FROM payments WHERE payments.agreement_id = agreements.id)::bigint
		FROM agreements
		INNER JOIN status ON agreements.status_id = status.id
		LEFT JOIN settings ON agreements.percentage_settings_id = settings.id
	)
`

const lnFrom string = `--sql
	FROM entries
	INNER JOIN users AS borrowers ON entries.user_id = borrowers.id
	CROSS JOIN LATERAL (
		SELECT MAX(payments.expected_payment_date) AS settlement
		FROM payments
		WHERE COALESCE(payments.loan_id, payments.agreement_id) = entries.id
	) AS derived
	WHERE
		(
			$1 = '' OR
			entries.folio ILIKE '%' || $1 || '%' OR
			borrowers.fullname ILIKE '%' || $1 || '%' OR
			borrowers.username ILIKE '%' || $1 || '%' OR
			borrowers.curp ILIKE '%' || $1 || '%'
		) AND
		(cardinality($2::uuid[]) = 0 OR entries.user_id = ANY($2::uuid[])) AND
		($3::date IS NULL OR entries.created >= $3::date) AND
		($4::date IS NULL OR entries.created < $4::date + 1) AND
		($5::date IS NULL OR derived.settlement >= $5::date) AND
		($6::date IS NULL OR derived.settlement < $6::date + 1) AND
		($7::numeric IS NULL OR entries.rate >= $7::numeric * 1000) AND
		($8::numeric IS NULL OR entries.rate <= $8::numeric * 1000) AND
		($9::int IS NULL OR entries.no_payments >= $9::int) AND
		($10::int IS NULL OR entries.no_payments <= $10::int) AND
		(
			cardinality($11::int[]) = 0 OR
			EXISTS (
				SELECT 1 FROM payments
				WHERE
					COALESCE(payments.loan_id, payments.agreement_id) = entries.id AND
					EXTRACT(ISODOW FROM payments.expected_payment_date)::int = ANY($11::int[])
			)
		) AND
		(
			cardinality($12::int[]) = 0 OR
			EXISTS (
				SELECT 1 FROM payments
				WHERE
					COALESCE(payments.loan_id, payments.agreement_id) = entries.id AND
					EXTRACT(DAY FROM payments.expected_payment_date)::int = ANY($12::int[])
			)
		) AND
		(
			NOT $13::boolean OR
			EXISTS (
				SELECT 1 FROM payments
				INNER JOIN payment_extras ON payment_extras.payment_id = payments.id
				WHERE COALESCE(payments.loan_id, payments.agreement_id) = entries.id AND payment_extras.concept = 'visit'
			)
		) AND
		(
			NOT $14::boolean OR
			EXISTS (
				SELECT 1 FROM payments
				INNER JOIN payment_extras ON payment_extras.payment_id = payments.id
				WHERE COALESCE(payments.loan_id, payments.agreement_id) = entries.id AND payment_extras.concept = 'mora'
			)
		) AND
		($15 = '' OR entries.type = $15) AND
		(cardinality($16::int[]) = 0 OR entries.no_payments = ANY($16::int[])) AND
		(cardinality($17::text[]) = 0 OR entries.slug = ANY($17::text[])) AND
		($18::numeric IS NULL OR entries.amount >= $18::numeric * 100) AND
		($19::numeric IS NULL OR entries.amount <= $19::numeric * 100) AND
		($20::numeric IS NULL OR entries.total >= $20::numeric * 100) AND
		($21::numeric IS NULL OR entries.total <= $21::numeric * 100)
`

const lnFromOne string = `--sql
	FROM loans
	INNER JOIN status ON loans.status_id = status.id
	INNER JOIN users AS borrowers ON loans.request_user_id = borrowers.id
	LEFT JOIN settings ON loans.rate_settings_id = settings.id
	CROSS JOIN LATERAL (
		SELECT
			CASE
				WHEN status.slug = 'active' AND EXISTS (
					SELECT 1
					FROM payments
					WHERE
						payments.loan_id = loans.id AND
						payments.expected_payment_date::date < CURRENT_DATE AND
						COALESCE((SELECT SUM(payment_details.amount) FROM payment_details WHERE payment_details.status_id = '052c0113-4293-4619-880a-f158aecdd476' AND payment_details.payment_id = payments.id), 0) < payments.amount
				) THEN 'expired'
				ELSE status.slug
			END AS slug,
			((loans.amount::bigint * (100000 + COALESCE(settings.value, 0)) + 50000) / 100000) AS total,
			(SELECT MAX(payments.expected_payment_date) FROM payments WHERE payments.loan_id = loans.id) AS settlement
	) AS derived
	WHERE loans.id = $1
`

const (
	LnQryCount string = `--sql
		` + lnEntries + `
		SELECT COUNT(*)` + lnFrom

	LnQryGet string = `--sql
		` + lnEntries + `
		SELECT
			entries.id,
			entries.folio,
			borrowers.id,
			borrowers.fullname,
			entries.slug,
			entries.type,
			entries.amount,
			entries.total,
			entries.rate,
			entries.no_payments,
			entries.created,
			entries.kind` + lnFrom + `
		ORDER BY
			-- the ones asked for on the website are waiting for an answer, they go first
			(entries.slug = 'requested') DESC,
			CASE WHEN $22 = 'asc' THEN entries.folio END ASC,
			CASE WHEN $22 = 'desc' THEN entries.folio END DESC,
			entries.created DESC,
			entries.id DESC
		LIMIT $23 OFFSET $24
	`
)

const (
	// the loan is locked so its payments are paid one by one
	LnQryLockActive string = `--sql
		SELECT
			loans.id,
			loans.amount,
			COALESCE(settings.value, 0)
		FROM loans
		INNER JOIN status ON loans.status_id = status.id
		LEFT JOIN settings ON loans.rate_settings_id = settings.id
		WHERE
			loans.id = $1 AND
			status.slug = 'active'
		FOR UPDATE OF loans
	`

	// where the money of a loan came from: the general cash has no user, investor percentage or
	// investment; an investor has a row for each investment it lent from (with the weight of its term)
	LnQryLoanLenders string = `--sql
		SELECT
			loan_details.amount,
			loan_details.cash_balance_id,
			loan_details.cash_balance_detail_id,
			cash_balances.user_id,
			COALESCE(investor_rate.value, 0),
			COALESCE(cash_balance_cycles.weight, 1)
		FROM loan_details
		INNER JOIN cash_balances ON loan_details.cash_balance_id = cash_balances.id
		LEFT JOIN settings AS investor_rate ON loan_details.percentage_settings_id = investor_rate.id
		LEFT JOIN cash_balance_details ON loan_details.cash_balance_detail_id = cash_balance_details.id
		LEFT JOIN cash_balance_cycles ON cash_balance_details.cash_balance_cycle_id = cash_balance_cycles.id
		WHERE loan_details.loan_id = $1
		ORDER BY cash_balances.user_id ASC NULLS FIRST, loan_details.id ASC
	`

	// money of a payment that enters a balance (the investment gets back what it lent & its gain)
	LnQryInsertDeposit string = `--sql
		INSERT INTO movements (
			folio,
			amount,
			type,
			cash_balance_id,
			cash_balance_detail_id,
			origin_payment_id,
			user_id
		) VALUES (
			$1, $2, 'deposit'::movement_type, $3, $4, $5, $6
		)
	`

	LnQryReturnInvestment string = `--sql
		UPDATE cash_balance_details
		SET
			current_amount = current_amount + $1,
			current_reward = current_reward + $2,
			last_update = $3
		WHERE id = $4
	`

	LnQryPaymentOfLoan string = `--sql
		SELECT 1 FROM payments WHERE id = $1 AND COALESCE(loan_id, agreement_id) = $2
	`
	LnQryDepositsTotal string = `--sql
		SELECT COUNT(*), COALESCE(SUM(amount) FILTER (WHERE status_id = '052c0113-4293-4619-880a-f158aecdd476'), 0)::bigint
		FROM payment_details
		WHERE payment_id = $1
	`
	LnQryDeposits string = `--sql
		SELECT
			payment_details.id,
			payment_details.payment_date,
			payment_details.type::text,
			payment_details.amount,
			payment_details.payment_type::text,
			payment_details.ticket IS NOT NULL,
			status.slug
		FROM payment_details
		INNER JOIN status ON payment_details.status_id = status.id
		WHERE payment_details.payment_id = $1
		ORDER BY payment_details.payment_date ASC, payment_details.id ASC
		LIMIT $2 OFFSET $3
	`
	LnQryInsertPaymentDetail string = `--sql
		INSERT INTO payment_details (amount, type, payment_date, payment_id, payment_type, ticket, status_id)
		VALUES ($1, $2::loan_payment_type, $3, $4, $5::loan_payment_method, $6, (SELECT id FROM status WHERE slug = $7))
	`
	// a payment of a payment that a borrower reported & wasn't answered yet
	LnQryPendingDeposits string = `--sql
		SELECT COUNT(*)
		FROM payment_details
		INNER JOIN status ON payment_details.status_id = status.id
		WHERE
			payment_details.payment_id = $1 AND
			status.slug = 'pending'
	`
	// the pending payment of a payment of a loan, locked while it is answered: its amount & the receipt
	LnQryLockDeposit string = `--sql
		SELECT
			payment_details.amount,
			status.slug
		FROM payment_details
		INNER JOIN status ON payment_details.status_id = status.id
		INNER JOIN payments ON payment_details.payment_id = payments.id
		WHERE
			payment_details.id = $1 AND
			payments.id = $2 AND
			COALESCE(payments.loan_id, payments.agreement_id) = $3
		FOR UPDATE OF payment_details
	`
	LnQryRejectDeposit string = `--sql
		UPDATE payment_details
		SET status_id = (SELECT id FROM status WHERE slug = 'rejected')
		WHERE id = $1
	`
	// accepting sets the day it was accepted, so the payments keep the order they were applied in
	LnQryAnswerDeposit string = `--sql
		UPDATE payment_details
		SET
			status_id = (SELECT id FROM status WHERE slug = $2),
			type = $3::loan_payment_type,
			payment_date = $4
		WHERE id = $1
	`
	// the receipt of a payment made to a payment of a loan
	LnQryDepositTicket string = `--sql
		SELECT payment_details.ticket
		FROM payment_details
		INNER JOIN payments ON payment_details.payment_id = payments.id
		WHERE
			payment_details.id = $1 AND
			payments.id = $2 AND
			COALESCE(payments.loan_id, payments.agreement_id) = $3
	`
	LnQryExecutePayment string = `--sql
		UPDATE payments
		SET status_id = (SELECT id FROM status WHERE slug = 'executed')
		WHERE id = $1
	`
	LnQryFinish string = `--sql
		UPDATE loans
		SET status_id = (SELECT id FROM status WHERE slug = 'finished')
		WHERE id = $1
	`

	// serializes the accrual of mora & the changes of the payments that depend on it
	LnQryLockExtras string = `--sql
		SELECT pg_advisory_xact_lock(hashtext('loan_payment_extras'))
	`

	// Mora of the payments that are late: one for every cycle of delay (a week, two on biweekly loans; the first one on the
	// first day) that doesn't have it yet. Each one is the percentage of mora over the ORIGINAL amount of
	// the payment. Only the payments of active loans that aren't paid in full have it.
	// $1: loan (null for all of them), $2: id of the mora setting, $3: its value (percentage x1000)
	LnQryAccrueMora string = `--sql
		WITH late AS (
			SELECT
				payments.id,
				payments.original_amount,
				CEIL((CURRENT_DATE - payments.expected_payment_date::date) / (CASE WHEN loans.type = 'biweekly' THEN 14.0 ELSE 7.0 END))::int AS weeks,
				(
					SELECT COUNT(*)
					FROM payment_extras
					WHERE payment_extras.payment_id = payments.id AND payment_extras.concept = 'mora'
				)::int AS moras
			FROM payments
			INNER JOIN loans ON payments.loan_id = loans.id
			INNER JOIN status ON loans.status_id = status.id
			WHERE
				status.slug = 'active' AND
				($1::uuid IS NULL OR loans.id = $1::uuid) AND
				payments.expected_payment_date::date < CURRENT_DATE AND
				COALESCE((SELECT SUM(payment_details.amount) FROM payment_details WHERE payment_details.status_id = '052c0113-4293-4619-880a-f158aecdd476' AND payment_details.payment_id = payments.id), 0) < payments.amount
		), added AS (
			INSERT INTO payment_extras (extra_amount, concept, settings_id, payment_id)
			SELECT
				((late.original_amount::bigint * $3::bigint + 50000) / 100000)::int,
				'mora'::payment_extra_concept,
				$2::uuid,
				late.id
			FROM late
			CROSS JOIN LATERAL generate_series(late.moras + 1, late.weeks)
			WHERE late.weeks > late.moras
			RETURNING payment_id, extra_amount
		)
		UPDATE payments
		SET amount = payments.amount + totals.total
		FROM (
			SELECT payment_id, SUM(extra_amount)::int AS total
			FROM added
			GROUP BY payment_id
		) AS totals
		WHERE payments.id = totals.payment_id
	`

	LnQryInsertExtra string = `--sql
		INSERT INTO payment_extras (extra_amount, concept, settings_id, payment_id)
		VALUES ($1, $2::payment_extra_concept, $3, $4)
	`
	LnQryAddToPayment string = `--sql
		UPDATE payments
		SET amount = amount + $1
		WHERE id = $2
	`

	// what a payment is made of: its original amount & its extras grouped by concept
	LnQryBreakdownBase string = `--sql
		SELECT original_amount FROM payments WHERE id = $1 AND COALESCE(loan_id, agreement_id) = $2
	`
	LnQryBreakdownExtras string = `--sql
		SELECT
			concept::text,
			COUNT(*),
			SUM(extra_amount)::bigint,
			MIN(extra_amount),
			MAX(extra_amount)
		FROM payment_extras
		WHERE payment_id = $1
		GROUP BY concept
	`

	// a loan or an agreement of the borrower
	LnQryOwnedBy string = `--sql
		SELECT 1 FROM loans WHERE id = $1 AND request_user_id = $2
		UNION ALL
		SELECT 1 FROM agreements WHERE id = $1 AND user_id = $2
		LIMIT 1
	`

	// payments that aren't paid in full of the active loans of a borrower, with what each one still owes
	LnQryBorrowerActiveLoans string = `--sql
		WITH owners AS (
			SELECT loans.id, loans.folio, loans.type::text AS type, loans.request_user_id AS user_id
			FROM loans
			INNER JOIN status ON loans.status_id = status.id
			WHERE status.slug = 'active'

			UNION ALL

			SELECT agreements.id, agreements.folio, 'weekly'::text, agreements.user_id
			FROM agreements
			INNER JOIN status ON agreements.status_id = status.id
			WHERE status.slug = 'active'
		)
		SELECT COUNT(*) FROM owners WHERE owners.user_id = $1
	`
	LnQryBorrowerDebts string = `--sql
		WITH owners AS (
			SELECT loans.id, loans.folio, loans.type::text AS type, loans.request_user_id AS user_id
			FROM loans
			INNER JOIN status ON loans.status_id = status.id
			WHERE status.slug = 'active'

			UNION ALL

			SELECT agreements.id, agreements.folio, 'weekly'::text, agreements.user_id
			FROM agreements
			INNER JOIN status ON agreements.status_id = status.id
			WHERE status.slug = 'active'
		)
		SELECT COUNT(*), COALESCE(SUM(owed.debt), 0)::bigint
		FROM (
			SELECT payments.amount - COALESCE((SELECT SUM(payment_details.amount) FROM payment_details WHERE payment_details.status_id = '052c0113-4293-4619-880a-f158aecdd476' AND payment_details.payment_id = payments.id), 0) AS debt
			FROM payments
			INNER JOIN owners ON COALESCE(payments.loan_id, payments.agreement_id) = owners.id
			WHERE owners.user_id = $1
		) AS owed
		WHERE owed.debt > 0
	`
	// the first payment that isn't paid in full (what it still owes, its day & the type of its loan)
	LnQryBorrowerNextPayment string = `--sql
		WITH owners AS (
			SELECT loans.id, loans.folio, loans.type::text AS type, loans.request_user_id AS user_id
			FROM loans
			INNER JOIN status ON loans.status_id = status.id
			WHERE status.slug = 'active'

			UNION ALL

			SELECT agreements.id, agreements.folio, 'weekly'::text, agreements.user_id
			FROM agreements
			INNER JOIN status ON agreements.status_id = status.id
			WHERE status.slug = 'active'
		)
		SELECT
			payments.amount - COALESCE((SELECT SUM(payment_details.amount) FROM payment_details WHERE payment_details.status_id = '052c0113-4293-4619-880a-f158aecdd476' AND payment_details.payment_id = payments.id), 0),
			payments.expected_payment_date,
			owners.type
		FROM payments
		INNER JOIN owners ON COALESCE(payments.loan_id, payments.agreement_id) = owners.id
		WHERE
			owners.user_id = $1 AND
			payments.amount > COALESCE((SELECT SUM(payment_details.amount) FROM payment_details WHERE payment_details.status_id = '052c0113-4293-4619-880a-f158aecdd476' AND payment_details.payment_id = payments.id), 0)
		ORDER BY payments.expected_payment_date ASC, payments.id ASC
		LIMIT 1
	`

	// Active loans with something to pay: its current payment (the first that isn't paid in full) with what
	// it still owes & its day, what the whole loan owes, & the data of the borrower & its guarantee.
	LnQryCalendar string = `--sql
		WITH owners AS (
			SELECT loans.id, loans.folio, loans.type::text AS type, loans.request_user_id AS user_id
			FROM loans
			INNER JOIN status ON loans.status_id = status.id
			WHERE status.slug = 'active'

			UNION ALL

			SELECT agreements.id, agreements.folio, 'weekly'::text, agreements.user_id
			FROM agreements
			INNER JOIN status ON agreements.status_id = status.id
			WHERE status.slug = 'active'
		)
		SELECT
			owners.id,
			owners.folio,
			owners.type,
			borrowers.fullname,
			borrowers.phone_number,
			borrowers.guarantee_fullname,
			borrowers.guarantee_phone_number,
			current.expected_payment_date,
			current.debt,
			totals.debt,
			current.expected_payment_date::date < CURRENT_DATE
		FROM owners
		INNER JOIN users AS borrowers ON owners.user_id = borrowers.id
		CROSS JOIN LATERAL (
			SELECT
				payments.expected_payment_date,
				payments.amount - COALESCE((SELECT SUM(payment_details.amount) FROM payment_details WHERE payment_details.status_id = '052c0113-4293-4619-880a-f158aecdd476' AND payment_details.payment_id = payments.id), 0) AS debt
			FROM payments
			WHERE
				COALESCE(payments.loan_id, payments.agreement_id) = owners.id AND
				payments.amount > COALESCE((SELECT SUM(payment_details.amount) FROM payment_details WHERE payment_details.status_id = '052c0113-4293-4619-880a-f158aecdd476' AND payment_details.payment_id = payments.id), 0)
			ORDER BY payments.expected_payment_date ASC, payments.id ASC
			LIMIT 1
		) AS current
		CROSS JOIN LATERAL (
			SELECT SUM(payments.amount - COALESCE((SELECT SUM(payment_details.amount) FROM payment_details WHERE payment_details.status_id = '052c0113-4293-4619-880a-f158aecdd476' AND payment_details.payment_id = payments.id), 0))::bigint AS debt
			FROM payments
			WHERE COALESCE(payments.loan_id, payments.agreement_id) = owners.id
		) AS totals
		ORDER BY borrowers.fullname ASC, owners.folio ASC
	`

	// a loan or an agreement (their ids never repeat)
	LnQryExists string = `--sql
		SELECT 1 FROM loans WHERE id = $1
		UNION ALL
		SELECT 1 FROM agreements WHERE id = $1
		LIMIT 1
	`

	// payments of a loan with what each one has got: the last payment date, whether part of it
	// was paid to capital (to reduce the number of payments) & whether its day has passed
	LnQryPayments string = `--sql
		SELECT
			payments.id,
			payments.amount,
			payments.original_amount,
			payments.expected_payment_date,
			COALESCE(SUM(payment_details.amount), 0)::bigint,
			MAX(payment_details.payment_date),
			COALESCE(BOOL_OR(payment_details.type = 'capital'), FALSE),
			payments.expected_payment_date::date < CURRENT_DATE
		FROM payments
		LEFT JOIN payment_details ON payment_details.payment_id = payments.id AND payment_details.status_id = '052c0113-4293-4619-880a-f158aecdd476'
		WHERE COALESCE(payments.loan_id, payments.agreement_id) = $1
		GROUP BY payments.id
		ORDER BY payments.expected_payment_date ASC, payments.id ASC
	`

	LnQryGetByID string = `--sql
		SELECT
			loans.id,
			loans.folio,
			derived.slug,
			loans.type::text,
			loans.amount,
			derived.total,
			COALESCE(settings.value, 0),
			loans.no_payments,
			loans.request_date,
			loans.resolution_date,
			borrowers.id,
			borrowers.fullname,
			borrowers.username,
			borrowers.phone_number,
			borrowers.curp,
			borrowers.address,
			borrowers.email` + lnFromOne + `
	`

	// payments already fulfilled (paid in full) & what has been paid back (every payment detail)
	LnQryPaid string = `--sql
		SELECT
			COUNT(*) FILTER (WHERE COALESCE((SELECT SUM(payment_details.amount) FROM payment_details WHERE payment_details.status_id = '052c0113-4293-4619-880a-f158aecdd476' AND payment_details.payment_id = payments.id), 0) >= payments.amount),
			COALESCE(SUM((SELECT SUM(payment_details.amount) FROM payment_details WHERE payment_details.status_id = '052c0113-4293-4619-880a-f158aecdd476' AND payment_details.payment_id = payments.id)), 0)::bigint
		FROM payments
		WHERE COALESCE(payments.loan_id, payments.agreement_id) = $1
	`

	// the places that lent money to a loan: the general cash balance has no user
	LnQryLenders string = `--sql
		SELECT
			users.fullname,
			users.username,
			loan_details.amount,
			loan_details.cash_balance_id
		FROM loan_details
		INNER JOIN cash_balances ON loan_details.cash_balance_id = cash_balances.id
		LEFT JOIN users ON cash_balances.user_id = users.id
		WHERE loan_details.loan_id = $1
		ORDER BY cash_balances.user_id ASC NULLS FIRST, loan_details.id ASC
	`

	// Every payment made to the payments of a loan, in the order they were made, with what its payment costs without
	// extras & what had been paid to that payment before: the base part of a payment is paid first, the rest are extras
	LnQryLoanDeposits string = `--sql
		SELECT
			payment_details.amount,
			payments.original_amount,
			COALESCE(
				SUM(payment_details.amount) OVER (
					PARTITION BY payment_details.payment_id
					ORDER BY payment_details.payment_date ASC, payment_details.id ASC
					ROWS BETWEEN UNBOUNDED PRECEDING AND 1 PRECEDING
				),
				0
			)::bigint
		FROM payment_details
		INNER JOIN payments ON payment_details.payment_id = payments.id
		WHERE
			COALESCE(payments.loan_id, payments.agreement_id) = $1 AND
			payment_details.status_id = '052c0113-4293-4619-880a-f158aecdd476'
		ORDER BY payment_details.payment_date ASC, payment_details.id ASC
	`

	// what the payments of a loan have deposited in every balance
	LnQryDepositedByBalance string = `--sql
		SELECT
			movements.cash_balance_id,
			SUM(movements.amount)::bigint
		FROM movements
		INNER JOIN payments ON movements.origin_payment_id = payments.id
		WHERE
			COALESCE(payments.loan_id, payments.agreement_id) = $1 AND
			movements.type = 'deposit'
		GROUP BY movements.cash_balance_id
	`
)

// Excel of the calendar of payments
const (
	LnCalendarCurrent string = "Al corriente"
	LnCalendarOverdue string = "Atrasado"
	// the most loans one Excel file has
	LnMaxExcelRows  int    = 10_000
	LnLoansSheet    string = "Préstamos"
	LnExcelFileMime string = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
)

var (
	LnExcelMoneyFormat   string = `"$"#,##0.00`
	LnExcelPercentFormat string = `0.00%`
	// weekdays from Monday to Sunday
	LnWeekdayNames    = []string{"Lunes", "Martes", "Miércoles", "Jueves", "Viernes", "Sábado", "Domingo"}
	LnLoansHeaders    = []string{"Folio", "Prestatario", "Estado", "Préstamo", "Total a pagar", "Interés", "No. Pagos"}
	LnCalendarHeaders = []string{"Prestatario", "Monto a pagar", "Deuda total", "Día de pago", "Fecha de pago", "Teléfono", "Aval", "Teléfono del aval", "Estado"}
)

// state titles of the table
var LnStatusTitles map[string]string = map[string]string{
	"requested": "Solicitado",
	"pending":   "Pendiente",
	"active":    "Al corriente",
	"rejected":  "Rechazado",
	"finished":  "Terminado",
	"expired":   "Expirado",
	"cancelled": "Cancelado",
}

var (
	LnErrNotFound         error = errors.New("Loan not found")
	LnErrNotActive        error = errors.New("Loan isn't active")
	LnErrPaymentAmount    error = errors.New("Payment amount not valid")
	LnErrPaymentNotNext   error = errors.New("Only the next payment can be paid")
	LnErrPaymentExceeds   error = errors.New("Payment amount greater than the debt of the payment")
	LnErrLoanExceeds      error = errors.New("Payment amount greater than the debt of the loan")
	LnErrVisitNotCurrent  error = errors.New("Only the current payment can have a visit")
	LnErrExtraSetting     error = errors.New("Extra setting not found")
	LnErrBorrowerInvalid  error = errors.New("Borrower doesn't exist or isn't active")
	LnErrPaymentsInvalid  error = errors.New("Number of payments not allowed for the loan type")
	LnErrRateNotFound     error = errors.New("Interest rate of the loan not found")
	LnErrAmountTooLarge   error = errors.New("Loan amount too large")
	LnErrFundsMismatch    error = errors.New("Funds don't add up to the loan amount")
	LnErrFundsInsufficent error = errors.New("Funds greater than what is available")
	LnErrNotPending       error = errors.New("Loan doesn't exist or isn't pending")
	LnErrNotCancellable   error = errors.New("Loan can't be cancelled")
	LnErrNotRequested     error = errors.New("Loan doesn't exist or isn't requested")
	LnErrTicketExists     error = errors.New("The payment of the loan was already registered")
	LnErrTicketStatus     error = errors.New("The payment of a loan can only be registered once it was approved")
	LnErrTicketNotFound   error = errors.New("Loan has no ticket")
	LnErrDepositPending   error = errors.New("The payment already has a pending deposit")
	LnErrDepositAnswered  error = errors.New("The deposit was already answered")
)
