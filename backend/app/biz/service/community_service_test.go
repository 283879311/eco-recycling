package service

import (
	"math"
	"testing"
)

// TestHaversineMeters 球面距离公式：球半径取 IUGG 平均半径时，
// 1° 弧长 = R * π/180 ≈ 111194.93 米。
func TestHaversineMeters(t *testing.T) {
	const oneDegree = 111194.93

	cases := []struct {
	 name                    string
		lat1, lng1, lat2, lng2 float64
		want                    float64
		tol                     float64
	}{
		{name: "同一点", lat1: 30.92, lng1: 121.47, lat2: 30.92, lng2: 121.47, want: 0, tol: 0.01},
		{name: "赤道1度经度", lat1: 0, lng1: 0, lat2: 0, lng2: 1, want: oneDegree, tol: 1},
		{name: "同经度1度纬度", lat1: 0, lng1: 0, lat2: 1, lng2: 0, want: oneDegree, tol: 1},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := haversineMeters(c.lat1, c.lng1, c.lat2, c.lng2)
			if math.Abs(got-c.want) > c.tol {
				t.Fatalf("距离 = %v 米，期望约 %v 米（容差 %v）", got, c.want, c.tol)
			}
		})
	}
}
