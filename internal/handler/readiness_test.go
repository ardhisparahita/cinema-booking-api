package handler

import (
	"errors"
	"net/http"
	"testing"
)

func TestBuildReadiness(t *testing.T) {
	boom := errors.New("connection refused")

	tests := []struct {
		name         string
		dbErr        error
		redisErr     error
		wantCode     int
		wantStatus   string
		wantDatabase string
		wantRedis    string
	}{
		{"everything is reachable", nil, nil, http.StatusOK, "ready", "ok", "ok"},
		{"database is down", boom, nil, http.StatusServiceUnavailable, "not_ready", "error", "ok"},
		{"redis is down", nil, boom, http.StatusServiceUnavailable, "not_ready", "ok", "error"},
		{"both are down", boom, boom, http.StatusServiceUnavailable, "not_ready", "error", "error"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, report := buildReadiness(tt.dbErr, tt.redisErr)

			if code != tt.wantCode {
				t.Errorf("code = %d, want %d", code, tt.wantCode)
			}

			if report.Status != tt.wantStatus || report.Database != tt.wantDatabase || report.Redis != tt.wantRedis {
				t.Errorf("report = %+v, want status=%s database=%s redis=%s",
					report, tt.wantStatus, tt.wantDatabase, tt.wantRedis)
			}
		})
	}
}

// Regression: satu cabang dulu mengembalikan "not ready" (dengan spasi) dan melaporkan
// Redis "ok" tanpa memeriksanya.
func TestBuildReadiness_NeverUsesTheSpacedStatus(t *testing.T) {
	for _, dbErr := range []error{nil, errors.New("x")} {
		for _, redisErr := range []error{nil, errors.New("x")} {
			if _, report := buildReadiness(dbErr, redisErr); report.Status == "not ready" {
				t.Errorf("status %q must be spelled not_ready", report.Status)
			}
		}
	}
}
