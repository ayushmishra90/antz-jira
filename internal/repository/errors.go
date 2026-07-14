package repository

import "errors"

var (
	ErrUserExists       = errors.New("user already exists")
	ErrUserNotFound     = errors.New("user not found")
	ErrTicketNotFound   = errors.New("ticket not found")
	ErrTokenNotFound    = errors.New("token not found")
	ErrInvalidTransition = errors.New("invalid status transition")
)