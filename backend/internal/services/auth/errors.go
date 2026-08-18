package services

import "errors"

var (
ErrUserNotFound      = errors.New("user not found")
ErrEmailExists       = errors.New("email already registered")
ErrInvalidCredentials = errors.New("invalid credentials")
)
