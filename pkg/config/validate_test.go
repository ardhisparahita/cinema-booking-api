package config

import (
	"strings"
	"testing"
)

func TestValidateJWT(t *testing.T) {
	long := strings.Repeat("a", MinJWTSecretLength)

	tests := []struct {
		name    string
		secret  string
		issuer  string
		wantErr bool
	}{
		{"valid", long, "cinema-booking-api", false},
		{"secret exactly at the minimum", long, "x", false},
		{"secret one character too short", long[:MinJWTSecretLength-1], "cinema-booking-api", true},
		{"empty secret", "", "cinema-booking-api", true},
		{"empty issuer", long, "", true},
		{"blank issuer", long, "   ", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateJWT(tt.secret, tt.issuer)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateJWT() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// Batas 32 karakter adalah aturan yang disepakati, jadi dikunci dengan angka absolut
// (bukan dihitung dari konstanta) supaya mengubah konstanta membuat test gagal.
func TestValidateJWT_MinimumIs32Characters(t *testing.T) {
	if MinJWTSecretLength != 32 {
		t.Errorf("MinJWTSecretLength = %d, want 32", MinJWTSecretLength)
	}

	if err := ValidateJWT(strings.Repeat("a", 31), "issuer"); err == nil {
		t.Error("a 31 character secret must be rejected")
	}

	if err := ValidateJWT(strings.Repeat("a", 32), "issuer"); err != nil {
		t.Errorf("a 32 character secret must be accepted, got %v", err)
	}

	if err := ValidateJWT(strings.Repeat("a", 44), "issuer"); err != nil {
		t.Errorf("a 44 character secret must be accepted, got %v", err)
	}
}

func TestValidateJWT_NeverLeaksTheSecret(t *testing.T) {
	err := ValidateJWT("short-secret", "issuer")
	if err == nil {
		t.Fatal("expected an error for a short secret")
	}

	if strings.Contains(err.Error(), "short-secret") {
		t.Errorf("error message must not contain the secret: %v", err)
	}
}

func TestParsePort(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    string
		wantErr bool
	}{
		{"empty uses the default", "", DefaultPort, false},
		{"blank uses the default", "  ", DefaultPort, false},
		{"valid", "8080", "8080", false},
		{"surrounding spaces are trimmed", " 8080 ", "8080", false},
		{"lowest port", "1", "1", false},
		{"highest port", "65535", "65535", false},
		{"zero", "0", "", true},
		{"negative", "-1", "", true},
		{"too large", "65536", "", true},
		{"not a number", "abc", "", true},
		{"with colon", ":8080", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParsePort(tt.raw)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ParsePort(%q) error = %v, wantErr %v", tt.raw, err, tt.wantErr)
			}

			if got != tt.want {
				t.Errorf("ParsePort(%q) = %q, want %q", tt.raw, got, tt.want)
			}
		})
	}
}
