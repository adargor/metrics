package errors

import "errors"

var (
	ErrValueIsNil   = errors.New("value is nil")
	ErrUnknownType  = errors.New("unknown metric type")
	ErrInvalidValue = errors.New("invalid metric value")
)
