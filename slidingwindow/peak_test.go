package slidingwindow

import "testing"

func TestPeakRequestsInMinute(t *testing.T) {
	tests := []struct {
		name    string
		seconds []int
		want    int
	}{
		{"empty log", nil, 0},
		{"59 seconds apart", []int{0, 59}, 2},
		{"60 seconds apart", []int{0, 60}, 1},
		{"same second", []int{10, 10, 10}, 3},
		{"peak before the last request", []int{0, 20, 45, 60, 65, 200}, 4},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := PeakRequestsInMinute(tc.seconds)
			if got != tc.want {
				t.Fatalf("got %d, want %d", got, tc.want)
			}
		})
	}
}
