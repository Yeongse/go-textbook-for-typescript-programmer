package amount

import "testing"

func TestFormat(t *testing.T) {
	got := Format(1234567)
	want := "1,234,567"
	if got != want {
		t.Errorf("Format(1234567) = %q, want %q", got, want)
	}
}
