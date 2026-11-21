package greet

import "testing"

func TestHello(t *testing.T) {
	got := Hello("Gopher")
	want := "Hello, Gopher!"
	if got != want {
		t.Errorf("Hello() = %q, want %q", got, want)
	}
}
