package main

import (
	"math"
	"testing"
	"time"
)

func TestComputeUptime_fixedWindow(t *testing.T) {
	if got := computeUptime(&DeviceStats{HeartbeatCount: 1}); math.Abs(got-100.0/480.0) > 1e-9 {
		t.Fatalf("1 beat: got %v", got)
	}
	if got := computeUptime(&DeviceStats{HeartbeatCount: 480}); got != 100 {
		t.Fatalf("480 beats: got %v", got)
	}
}

func TestComputeUptime_noHeartbeats(t *testing.T) {
	if got := computeUptime(&DeviceStats{}); got != 0 {
		t.Fatalf("got %v want 0", got)
	}
}

func TestComputeAvgUploadString(t *testing.T) {
	if s := computeAvgUploadString(&DeviceStats{}); s != "0s" {
		t.Fatalf("empty: got %q", s)
	}
	d := &DeviceStats{UploadSumNanos: 4e9, UploadCount: 2}
	if got := computeAvgUploadString(d); got != (2 * time.Second).String() {
		t.Fatalf("got %q want 2s", got)
	}
}

func TestComputeUptime_simulatorExpectedPercents(t *testing.T) {
	cases := []struct {
		beats int64
		want  float64
	}{
		{480, 100.00000},
		{479, 99.79167},
		{474, 98.75000},
		{446, 92.91667},
	}
	for _, tc := range cases {
		got := computeUptime(&DeviceStats{HeartbeatCount: tc.beats})
		if math.Abs(got-tc.want) > 0.0001 {
			t.Fatalf("beats=%d: got %v want %v", tc.beats, got, tc.want)
		}
	}
}
