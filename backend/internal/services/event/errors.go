package services

import "errors"

var (
ErrEventNotFound       = errors.New("event not found")
ErrCheckpointNotFound  = errors.New("checkpoint not found")
ErrParticipantNotFound = errors.New("participant not found")
ErrEventFull           = errors.New("event has reached maximum participants")
ErrInvalidAccessCode   = errors.New("invalid access code")
ErrUnauthorized        = errors.New("unauthorized access")
ErrSubscriptionLimit   = errors.New("subscription limit reached")
)
