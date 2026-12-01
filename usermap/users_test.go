package usermap

import "testing"

func TestCountUniqueUsers(t *testing.T) {
	ids := []string{"u2", "u1", "u2", "u3", "u1"}

	if got := CountUniqueUsers(ids); got != 3 {
		t.Errorf("got %d unique users, want 3", got)
	}

	if got := CountUniqueUsers(nil); got != 0 {
		t.Errorf("empty input: got %d unique users, want 0", got)
	}
}
