package core

import "errors"

var (
	ErrEmptyPhrase     = errors.New("phrase must not be empty")
	ErrNoSearchTerms   = errors.New("phrase does not contain searchable terms")
	ErrTooManyRequests = errors.New("query limit exceeds maximum allowed")
)

