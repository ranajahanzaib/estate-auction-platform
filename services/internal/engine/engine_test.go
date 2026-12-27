package engine

import "testing"

func TestPrice(t *testing.T) {
	for _, tc := range []struct {
		offers []int64
		want   int64
	}{{nil, 0}, {[]int64{5000}, 1000}, {[]int64{5000, 3000}, 3500}, {[]int64{3000, 3000}, 3000}, {[]int64{1200, 1100}, 1200}} {
		if got := Price(1000, 500, tc.offers); got != tc.want {
			t.Errorf("%v: got %d want %d", tc.offers, got, tc.want)
		}
	}
}
