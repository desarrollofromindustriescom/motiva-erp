package loans

import "testing"

func TestQuotation(t *testing.T) {
	// $1,000 weekly to 4 payments with 56%
	got := quotation(100_000, 56_000, 4)

	if got.Payment != 390 || got.LastPayment != 390 || got.Total != 1560 || got.NoPayments != 4 {
		t.Errorf("got %+v", *got)
	}
}

func TestQuotationLastPaymentTakesTheRounding(t *testing.T) {
	// $1,000 with 10% in 3 payments: 1100 / 3
	got := quotation(100_000, 10_000, 3)

	if got.Payment != 366.67 || got.LastPayment != 366.66 || got.Total != 1100 {
		t.Errorf("got %+v", *got)
	}
}
