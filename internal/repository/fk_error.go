package repository

import (
	"errors"

	appErrors "github.com/ardhisparahita/cinema-booking-api/internal/errors"
	"github.com/go-sql-driver/mysql"
)

const (
	// ER_ROW_IS_REFERENCED: "Cannot delete or update a parent row".
	mysqlErrRowIsReferenced = 1217
	// ER_ROW_IS_REFERENCED_2: versi pesan yang dipakai InnoDB untuk foreign key.
	mysqlErrRowIsReferenced2 = 1451
)

func isForeignKeyViolation(err error) bool {
	var mysqlErr *mysql.MySQLError

	if !errors.As(err, &mysqlErr) {
		return false
	}

	return mysqlErr.Number == mysqlErrRowIsReferenced || mysqlErr.Number == mysqlErrRowIsReferenced2
}

// mapDeleteError menerjemahkan pelanggaran foreign key saat DELETE menjadi
// ErrResourceInUse. Error lain dikembalikan apa adanya.
func mapDeleteError(err error) error {
	if isForeignKeyViolation(err) {
		return appErrors.ErrResourceInUse
	}

	return err
}
