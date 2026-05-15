package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
)

type errMsg struct {
	Msg string `json:"msg"`
}

type heartbeatBody struct {
	SentAt string `json:"sent_at"`
}

type statsBody struct {
	SentAt     string `json:"sent_at"`
	UploadTime int64  `json:"upload_time"`
}

type getStatsResponse struct {
	AvgUploadTime string  `json:"avg_upload_time"`
	Uptime        float64 `json:"uptime"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, errMsg{Msg: msg})
}

// apiV1Handler routes /api/v1/devices/{device_id}/heartbeat|stats
func apiV1Handler(store *Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/"), "/")
		parts := strings.Split(path, "/")
		// api, v1, devices, {device_id}, {action}
		if len(parts) != 5 || parts[0] != "api" || parts[1] != "v1" || parts[2] != "devices" {
			writeErr(w, http.StatusNotFound, "not found")
			return
		}
		deviceID := parts[3]
		action := parts[4]

		switch {
		case action == "heartbeat" && r.Method == http.MethodPost:
			handleHeartbeat(w, r, store, deviceID)
		case action == "stats" && r.Method == http.MethodPost:
			handlePostStats(w, r, store, deviceID)
		case action == "stats" && r.Method == http.MethodGet:
			handleGetStats(w, store, deviceID)
		default:
			writeErr(w, http.StatusNotFound, "not found")
		}
	}
}

func handleHeartbeat(w http.ResponseWriter, r *http.Request, store *Store, deviceID string) {
	var body heartbeatBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusInternalServerError, "invalid json")
		return
	}
	sentAt, err := time.Parse(time.RFC3339Nano, body.SentAt)
	if err != nil {
		sentAt, err = time.Parse(time.RFC3339, body.SentAt)
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "invalid sent_at")
		return
	}
	if err := store.RecordHeartbeat(deviceID, sentAt); errors.Is(err, errUnknownDevice) {
		writeErr(w, http.StatusNotFound, "device not found")
		return
	} else if err != nil {
		writeErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func handlePostStats(w http.ResponseWriter, r *http.Request, store *Store, deviceID string) {
	var body statsBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusInternalServerError, "invalid json")
		return
	}
	if _, err := time.Parse(time.RFC3339Nano, body.SentAt); err != nil {
		if _, err2 := time.Parse(time.RFC3339, body.SentAt); err2 != nil {
			writeErr(w, http.StatusInternalServerError, "invalid sent_at")
			return
		}
	}
	if err := store.RecordUpload(deviceID, body.UploadTime); errors.Is(err, errUnknownDevice) {
		writeErr(w, http.StatusNotFound, "device not found")
		return
	} else if errors.Is(err, ErrInvalidUpload) {
		writeErr(w, http.StatusInternalServerError, "invalid upload_time")
		return
	} else if err != nil {
		writeErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func handleGetStats(w http.ResponseWriter, store *Store, deviceID string) {
	uptime, avg, err := store.Stats(deviceID)
	if errors.Is(err, errUnknownDevice) {
		writeErr(w, http.StatusNotFound, "device not found")
		return
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, getStatsResponse{
		AvgUploadTime: avg,
		Uptime:        uptime,
	})
}
