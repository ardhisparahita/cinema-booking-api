package telemetry

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// parseOTLPEndpoint menerima dua bentuk endpoint:
//   - "host:port"            -> koneksi tanpa TLS
//   - "http(s)://host:port"  -> skema menentukan TLS; "http" tanpa TLS, "https" dengan TLS
//
// Bentuk URL adalah yang dibaca SDK OpenTelemetry dari OTEL_EXPORTER_OTLP_ENDPOINT. Memakai
// "host:port" di variabel itu membuat SDK mencatat error "parse url" walau exporter tetap jalan.
func parseOTLPEndpoint(raw string) (hostPort string, insecure bool, err error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", false, errors.New("OTLP endpoint is empty")
	}

	if !strings.Contains(raw, "://") {
		return raw, true, nil
	}

	u, err := url.Parse(raw)
	if err != nil {
		return "", false, fmt.Errorf("invalid OTLP endpoint %q: %w", raw, err)
	}

	if u.Host == "" {
		return "", false, fmt.Errorf("invalid OTLP endpoint %q: host is missing", raw)
	}

	switch u.Scheme {
	case "http":
		return u.Host, true, nil
	case "https":
		return u.Host, false, nil
	default:
		return "", false, fmt.Errorf("invalid OTLP endpoint %q: scheme must be http or https", raw)
	}
}
