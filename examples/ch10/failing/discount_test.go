package failing

import "testing"

func TestDiscount(t *testing.T) {
	if got := Discount(100, false); got != 90 {
		t.Errorf("Discount(100, false) = %d, want 90", got)
	}
	if got := Discount(100, true); got != 80 {
		t.Errorf("Discount(100, true) = %d, want 80", got)
	}
}
