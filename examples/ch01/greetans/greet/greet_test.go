package greet

import "testing"

func TestHello(t *testing.T) {
	if got, want := Hello("Gopher"), "Hello, Gopher!"; got != want {
		t.Errorf("Hello() = %q, want %q", got, want)
	}
}

func TestBye(t *testing.T) {
	if got, want := Bye("Gopher"), "Bye, Gopher!"; got != want {
		t.Errorf("Bye() = %q, want %q", got, want)
	}
}
