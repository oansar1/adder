package main

import "testing"

func TestPort(t *testing.T) {
	t.Setenv("PORT", "")
	if got := port(); got != "8080" {
		t.Fatalf("port() = %q with PORT unset, want 8080", got)
	}

	t.Setenv("PORT", "9090")
	if got := port(); got != "9090" {
		t.Fatalf("port() = %q, want 9090", got)
	}
}
