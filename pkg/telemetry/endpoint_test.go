package telemetry

import "testing"

func TestParseOTLPEndpoint(t *testing.T) {
	tests := []struct {
		name         string
		raw          string
		wantHostPort string
		wantInsecure bool
		wantErr      bool
	}{
		{"host and port", "127.0.0.1:4317", "127.0.0.1:4317", true, false},
		{"hostname and port", "jaeger:4317", "jaeger:4317", true, false},
		{"surrounding spaces", "  127.0.0.1:4317  ", "127.0.0.1:4317", true, false},
		{"http url", "http://127.0.0.1:4317", "127.0.0.1:4317", true, false},
		{"http url with trailing slash", "http://jaeger:4317/", "jaeger:4317", true, false},
		{"https url", "https://collector.example.com:4317", "collector.example.com:4317", false, false},
		{"empty", "", "", false, true},
		{"blank", "   ", "", false, true},
		{"unsupported scheme", "ftp://127.0.0.1:4317", "", false, true},
		{"missing host", "http://", "", false, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hostPort, insecure, err := parseOTLPEndpoint(tt.raw)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseOTLPEndpoint(%q) error = %v, wantErr %v", tt.raw, err, tt.wantErr)
			}

			if hostPort != tt.wantHostPort || insecure != tt.wantInsecure {
				t.Errorf("parseOTLPEndpoint(%q) = (%q, %v), want (%q, %v)",
					tt.raw, hostPort, insecure, tt.wantHostPort, tt.wantInsecure)
			}
		})
	}
}
