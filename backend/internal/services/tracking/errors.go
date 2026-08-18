package services

import "errors"

var (
ErrLocationNotFound = errors.New("location not found")
ErrInvalidCoords    = errors.New("invalid coordinates")
)
