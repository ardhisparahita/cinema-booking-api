package utils

import (
	"errors"
	"testing"

	"github.com/go-playground/validator/v10"
)

type validatorSample struct {
	Email    string   `json:"email" validate:"required,email"`
	Password string   `json:"password" validate:"required,min=8,max=72"`
	Method   string   `json:"payment_method" validate:"required,oneof=qris e_wallet"`
	SeatIDs  []uint   `json:"seat_ids" validate:"required,min=1"`
	Note     string   `json:"note,omitempty" validate:"max=3"`
	Plain    string   `validate:"required"`
	Ignored  string   `json:"-" validate:"required"`
	Tags     []string `json:"tags" validate:"omitempty,max=2"`
}

func fieldErrors(t *testing.T, err error) map[string]string {
	t.Helper()

	var ve validator.ValidationErrors
	if !errors.As(err, &ve) {
		t.Fatalf("expected validator.ValidationErrors, got %T: %v", err, err)
	}

	return ValidationError(ve)
}

func TestValidationStruct_Valid(t *testing.T) {
	v := validatorSample{
		Email:    "user@example.com",
		Password: "password123",
		Method:   "qris",
		SeatIDs:  []uint{1, 2},
		Plain:    "x",
		Ignored:  "x",
	}

	if err := ValidationStruct(v); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestValidationError_UsesJSONFieldNames(t *testing.T) {
	errs := fieldErrors(t, ValidationStruct(validatorSample{}))

	want := map[string]string{
		"email":          "this field is required",
		"password":       "this field is required",
		"payment_method": "this field is required",
		"seat_ids":       "this field is required",
		"Plain":          "this field is required",
		"Ignored":        "this field is required",
	}

	for field, msg := range want {
		if errs[field] != msg {
			t.Errorf("errs[%q] = %q, want %q (all: %v)", field, errs[field], msg, errs)
		}
	}

	for _, wrong := range []string{"Email", "Password", "SeatIDs", "seatids"} {
		if _, ok := errs[wrong]; ok {
			t.Errorf("unexpected key %q in errors: %v", wrong, errs)
		}
	}
}

func TestValidationError_Messages(t *testing.T) {
	errs := fieldErrors(t, ValidationStruct(validatorSample{
		Email:    "not-an-email",
		Password: "short",
		Method:   "cash",
		SeatIDs:  []uint{},
		Note:     "too long",
		Plain:    "x",
		Ignored:  "x",
		Tags:     []string{"a", "b", "c"},
	}))

	want := map[string]string{
		"email":          "invalid email format",
		"password":       "must be at least 8",
		"payment_method": "must be one of: qris e_wallet",
		"seat_ids":       "this field is required",
		"note":           "must be at most 3",
		"tags":           "must be at most 2",
	}

	for field, msg := range want {
		if errs[field] != msg {
			t.Errorf("errs[%q] = %q, want %q (all: %v)", field, errs[field], msg, errs)
		}
	}
}

func TestValidationError_PasswordTooLongForBcrypt(t *testing.T) {
	long := make([]byte, 73)
	for i := range long {
		long[i] = 'a'
	}

	errs := fieldErrors(t, ValidationStruct(validatorSample{
		Email:    "user@example.com",
		Password: string(long),
		Method:   "qris",
		SeatIDs:  []uint{1},
		Plain:    "x",
		Ignored:  "x",
	}))

	if errs["password"] != "must be at most 72" {
		t.Errorf("password error = %q, want %q", errs["password"], "must be at most 72")
	}
}
