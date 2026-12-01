package concurrency

import (
	"slices"
	"testing"
)

func TestCheckServices(t *testing.T) {
	services := []string{"orders", "payments", "inventory"}

	check := func(service string) bool {
		return service != "payments"
	}

	got := CheckServices(services, check)
	want := []bool{true, false, true}

	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
