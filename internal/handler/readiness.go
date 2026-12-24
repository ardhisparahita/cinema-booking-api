package handler

import "net/http"

const (
	readinessReady    = "ready"
	readinessNotReady = "not_ready"

	componentOK    = "ok"
	componentError = "error"
)

// readinessReport adalah isi response GET /readyz.
type readinessReport struct {
	Status   string `json:"status"`
	Database string `json:"database"`
	Redis    string `json:"redis"`
}

// buildReadiness mengubah hasil pengecekan MySQL dan Redis menjadi status HTTP dan laporan.
// Kedua dependency selalu diperiksa, dan nilai status-nya hanya "ready" atau "not_ready".
func buildReadiness(dbErr, redisErr error) (int, readinessReport) {
	report := readinessReport{
		Status:   readinessReady,
		Database: componentOK,
		Redis:    componentOK,
	}

	if dbErr != nil {
		report.Database = componentError
		report.Status = readinessNotReady
	}

	if redisErr != nil {
		report.Redis = componentError
		report.Status = readinessNotReady
	}

	if report.Status != readinessReady {
		return http.StatusServiceUnavailable, report
	}

	return http.StatusOK, report
}
