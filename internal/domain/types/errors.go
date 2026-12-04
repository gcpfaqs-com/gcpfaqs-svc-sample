package types

import "errors"

var (
	ErrReplacemeNotFound      = errors.New("Replaceme not found")
	ErrReplacemeAlreadyExists = errors.New("Replaceme already exists")
	ErrInvalidStatus          = errors.New("invalid device status")
)
