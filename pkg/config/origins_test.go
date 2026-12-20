package config

import (
	"reflect"
	"testing"
)

func TestParseOrigins(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want []string
	}{
		{"empty", "", nil},
		{"only separators and spaces", " , ,, ", nil},
		{"single origin", "http://localhost:5173", []string{"http://localhost:5173"}},
		{"several origins", "http://localhost:5173,https://app.example.com", []string{"http://localhost:5173", "https://app.example.com"}},
		{"spaces are trimmed", " http://localhost:5173 ,  https://app.example.com ", []string{"http://localhost:5173", "https://app.example.com"}},
		{"trailing slash is removed", "http://localhost:5173/,https://app.example.com//", []string{"http://localhost:5173", "https://app.example.com"}},
		{"empty entries are skipped", "http://localhost:5173,,https://app.example.com,", []string{"http://localhost:5173", "https://app.example.com"}},
		{"explicit wildcard is kept as given", "*", []string{"*"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ParseOrigins(tt.raw); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ParseOrigins(%q) = %#v, want %#v", tt.raw, got, tt.want)
			}
		})
	}
}
