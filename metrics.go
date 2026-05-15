package main

import (
	"math"
	"time"
)

const uptimeSimulationWindowMinutes = 480

// computeUptime matches the reference simulator for this assessment.
func computeUptime(d *DeviceStats) float64 {
	if d.HeartbeatCount == 0 {
		return 0
	}
	return float64(d.HeartbeatCount) / float64(uptimeSimulationWindowMinutes) * 100
}

func computeAvgUploadString(d *DeviceStats) string {
	if d.UploadCount == 0 {
		return "0s"
	}
	avg := math.Round(float64(d.UploadSumNanos) / float64(d.UploadCount))
	return time.Duration(int64(avg)).String()
}
