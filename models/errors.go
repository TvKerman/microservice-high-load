package models

import "errors"

var (
	ErrInvalidName  = errors.New("name is required")
	ErrInvalidEmail = errors.New("invalid email format")
	ErrNotFound     = errors.New("user not found")
)
