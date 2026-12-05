package concurrency

import (
	"slices"
	"testing"
)

func TestCheckServicesWithPool(t *testing.T) {
	services := []string{"orders", "payments", "inventory", "search", "email"}

	check := func(service string) bool {
		return service != "payments" && service != "email"
	}

	got := CheckServicesWithPool(services, check)
	want := []bool{true, false, true, true, false}

	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
