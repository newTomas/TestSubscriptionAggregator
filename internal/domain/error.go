package domain

import "errors"

var (
	ErrNotFound      = errors.New("ErrNotFound")
	ErrAlreadyExists = errors.New("ErrAlreadyExists")
	ErrValidation    = errors.New("ErrValidation")
)
