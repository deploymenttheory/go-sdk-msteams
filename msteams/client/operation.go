package client

import "errors"

var (
	ErrOperation      = errors.New("invalid operation receipt")
	ErrOperationState = errors.New("operation resource identity does not match the request")
)
