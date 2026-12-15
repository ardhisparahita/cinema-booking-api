package utils

import (
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
)

var Validate *validator.Validate

func init() {
	Validate = validator.New()

	Validate.RegisterTagNameFunc(func(f reflect.StructField) string {
		name := strings.SplitN(f.Tag.Get("json"), ",", 2)[0]
		if name == "" || name == "-" {
			return f.Name
		}
		return name
	})
}

func ValidationStruct(data any) error {
	return Validate.Struct(data)
}

func ValidationError(err validator.ValidationErrors) map[string]string {
	errs := make(map[string]string)

	for _, e := range err {
		errs[e.Field()] = customMessage(e.Tag(), e.Param())
	}

	return errs
}

func customMessage(tag, param string) string {
	switch tag {
	case "required":
		return "this field is required"
	case "email":
		return "invalid email format"
	case "min":
		return "must be at least " + param
	case "max":
		return "must be at most " + param
	case "gt":
		return "must be greater than " + param
	case "gte":
		return "must be greater than or equal to " + param
	case "lte":
		return "must be less than or equal to " + param
	case "oneof":
		return "must be one of: " + param
	case "eqfield":
		return "does not match field " + param
	default:
		return "validation failed: " + tag
	}
}
