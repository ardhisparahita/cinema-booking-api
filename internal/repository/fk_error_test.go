package repository

import (
	"errors"
	"fmt"
	"testing"

	appErrors "github.com/ardhisparahita/cinema-booking-api/internal/errors"
	"github.com/go-sql-driver/mysql"
)

func TestIsForeignKeyViolation(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"nil", nil, false},
		{"plain error", errors.New("boom"), false},
		{"mysql 1451 (parent row is referenced)", &mysql.MySQLError{Number: 1451}, true},
		{"mysql 1217 (parent row is referenced)", &mysql.MySQLError{Number: 1217}, true},
		{"mysql 1452 (child row, other direction)", &mysql.MySQLError{Number: 1452}, false},
		{"mysql 1062 (duplicate entry)", &mysql.MySQLError{Number: 1062}, false},
		{"wrapped 1451", fmt.Errorf("delete failed: %w", &mysql.MySQLError{Number: 1451}), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isForeignKeyViolation(tt.err); got != tt.want {
				t.Errorf("isForeignKeyViolation() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMapDeleteError(t *testing.T) {
	t.Run("foreign key violation becomes ErrResourceInUse", func(t *testing.T) {
		err := mapDeleteError(&mysql.MySQLError{Number: 1451})
		if !errors.Is(err, appErrors.ErrResourceInUse) {
			t.Errorf("error = %v, want ErrResourceInUse", err)
		}
	})

	t.Run("other errors pass through unchanged", func(t *testing.T) {
		original := errors.New("connection lost")

		if err := mapDeleteError(original); err != original {
			t.Errorf("error = %v, want the original error", err)
		}
	})

	t.Run("nil stays nil", func(t *testing.T) {
		if err := mapDeleteError(nil); err != nil {
			t.Errorf("error = %v, want nil", err)
		}
	})
}
