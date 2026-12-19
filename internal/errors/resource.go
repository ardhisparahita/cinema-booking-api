package errors

import "errors"

// ErrResourceInUse dikembalikan saat data tidak bisa dihapus karena masih
// dirujuk data lain (pelanggaran foreign key RESTRICT).
var ErrResourceInUse = errors.New("resource is still referenced by other data")
