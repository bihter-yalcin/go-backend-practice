package latency

import (
	"slices"
	"testing"
)

func TestSlowestThree(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		want []int
	}{
		{"mixed durations", []int{120, 800, 250, 600, 900, 100}, []int{900, 800, 600}},
		{"two requests", []int{100, 300}, []int{300, 100}},
		{"equal durations", []int{500, 100, 500, 200}, []int{500, 500, 200}},
		{"no requests", nil, []int{}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := SlowestThree(tc.in)
			if !slices.Equal(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}
