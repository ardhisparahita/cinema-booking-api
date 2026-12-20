package config

import "strings"

// ParseOrigins memecah daftar origin yang dipisah koma (misalnya dari CORS_ALLOWED_ORIGINS).
// Spasi dan garis miring di akhir dibuang karena browser mengirim header Origin tanpa
// garis miring akhir, sehingga "http://localhost:5173/" tidak akan pernah cocok.
// Entri kosong diabaikan.
func ParseOrigins(raw string) []string {
	var origins []string

	for _, part := range strings.Split(raw, ",") {
		origin := strings.TrimRight(strings.TrimSpace(part), "/")
		if origin != "" {
			origins = append(origins, origin)
		}
	}

	return origins
}
