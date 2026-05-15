package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"sync"
	"time"
)

// Store holds per-device telemetry aggregates.
type Store struct {
	mu      sync.RWMutex
	devices map[string]*DeviceStats
}

// DeviceStats aggregates heartbeats and upload durations for one device.
type DeviceStats struct {
	HeartbeatCount int64
	UploadSumNanos   int64
	UploadCount      int64
}

// NewStoreFromCSV reads device_id rows from path and returns a store with empty stats per device.
func NewStoreFromCSV(path string) (*Store, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	r := csv.NewReader(f)
	header, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("read header: %w", err)
	}
	if len(header) < 1 || header[0] != "device_id" {
		return nil, fmt.Errorf("expected first column device_id, got %v", header)
	}

	devices := make(map[string]*DeviceStats)
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read row: %w", err)
		}
		if len(rec) < 1 || rec[0] == "" {
			continue
		}
		id := rec[0]
		if _, dup := devices[id]; dup {
			return nil, fmt.Errorf("duplicate device_id: %s", id)
		}
		devices[id] = &DeviceStats{}
	}
	if len(devices) == 0 {
		return nil, fmt.Errorf("no devices in %s", path)
	}
	return &Store{devices: devices}, nil
}

// RecordHeartbeat increments heartbeat count for each valid POST.
func (s *Store) RecordHeartbeat(deviceID string, _ time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	d, ok := s.devices[deviceID]
	if !ok {
		return errUnknownDevice
	}
	d.HeartbeatCount++
	return nil
}

// RecordUpload adds one upload duration sample.
func (s *Store) RecordUpload(deviceID string, uploadNanos int64) error {
	if uploadNanos < 0 {
		return ErrInvalidUpload
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	d, ok := s.devices[deviceID]
	if !ok {
		return errUnknownDevice
	}
	d.UploadSumNanos += uploadNanos
	d.UploadCount++
	return nil
}

// Stats returns computed uptime percentage and avg upload duration string for a known device.
func (s *Store) Stats(deviceID string) (uptime float64, avgUpload string, err error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	d, ok := s.devices[deviceID]
	if !ok {
		return 0, "", errUnknownDevice
	}
	uptime = computeUptime(d)
	avgUpload = computeAvgUploadString(d)
	return uptime, avgUpload, nil
}

var errUnknownDevice = errors.New("unknown device")

// ErrInvalidUpload is returned when upload_time is negative.
var ErrInvalidUpload = errors.New("invalid upload_time")
