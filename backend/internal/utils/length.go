package utils

import (
	"unicode/utf8"

	"agnis-crm/internal/entities"
)

// Length checks Unicode character counts and returns an API field error if invalid.
func Length(field, value string, min, max int) *entities.FieldError {
	length := utf8.RuneCountInString(value)
	if length < min {
		return &entities.FieldError{Field: field, Message: "обязательное поле"}
	}
	if length > max {
		return &entities.FieldError{Field: field, Message: "превышена допустимая длина"}
	}
	return nil
}
