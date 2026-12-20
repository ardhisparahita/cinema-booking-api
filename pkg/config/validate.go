package config

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// MinJWTSecretLength adalah panjang minimum JWT_SECRET. Secret HS256 yang pendek
// mudah ditebak lewat brute force.
const MinJWTSecretLength = 32

// DefaultPort dipakai kalau PORT tidak diisi.
const DefaultPort = "3000"

// ValidateJWT memastikan konfigurasi JWT layak dipakai. Isi secret tidak pernah
// dimasukkan ke pesan error, hanya panjangnya.
func ValidateJWT(secret, issuer string) error {
	if len(secret) < MinJWTSecretLength {
		return fmt.Errorf("JWT_SECRET must be at least %d characters (got %d)", MinJWTSecretLength, len(secret))
	}

	if strings.TrimSpace(issuer) == "" {
		return errors.New("JWT_ISSUER must not be empty")
	}

	return nil
}

// ParsePort mengembalikan port yang valid sebagai string. Nilai kosong berarti DefaultPort.
func ParsePort(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return DefaultPort, nil
	}

	port, err := strconv.Atoi(raw)
	if err != nil || port < 1 || port > 65535 {
		return "", fmt.Errorf("invalid PORT %q: must be a number between 1 and 65535", raw)
	}

	return strconv.Itoa(port), nil
}
