package loans

import (
	"context"
	"math"

	"motiva-erp/backend/src/features/data/database"
	"motiva-erp/backend/src/features/data/repository"
	"motiva-erp/backend/src/interfaces/controller"
)

/**
 * What a loan with these terms would cost with the interest that is active, calculated the
 * same way as when it is granted. Nothing is saved.
 */
func GetQuotation(ctx context.Context, amount float64, loanType string, noPayments int) (*controller.QuotationPreview, error) {
	if !validTerms(loanType, noPayments) {
		return nil, repository.LnErrPaymentsInvalid
	}

	interest, err := activeSetting(ctx, database.GetPool(), settingSlug(loanType, "rate", noPayments))

	if err != nil {
		return nil, err
	}

	return quotation(int64(math.Round(amount*100)), interest.value, noPayments), nil
}

/**
 * Amounts of a loan of `amount` cents: the last payment takes what is left of the rounding,
 * as the payments that are created for the loan
 */
func quotation(amount int64, rateValue int64, noPayments int) *controller.QuotationPreview {
	total, payment := quote(amount, rateValue, noPayments)

	return &controller.QuotationPreview{
		Payment:     float64(payment) / 100,
		LastPayment: float64(total-payment*int64(noPayments-1)) / 100,
		Total:       float64(total) / 100,
		NoPayments:  noPayments,
	}
}
