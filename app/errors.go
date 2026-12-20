package app

import "errors"

var (
	errUnknownCommand = errors.New("unknown command")
	errNoStore        = errors.New("no storage on this build")
)

type fieldError struct{ msg string }

func (e fieldError) Error() string { return e.msg }

func errMissing(field string) error { return fieldError{"missing " + field} }

func errRange(field, want string) error { return fieldError{field + " must be " + want} }
