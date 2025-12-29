package core

import "errors"

var (
	ErrBadArguments     = errors.New("arguments are not acceptable")
	ErrAlreadyExists    = errors.New("resource or task already exists")
	ErrUpdateInProgress = errors.New("update is already in progress")
)

var (
	ErrWordsUnavailable = errors.New("words service unavailable")
	ErrWordsOverloaded  = errors.New("words service overloaded")
	ErrWordsInternal    = errors.New("words internal error")
)

var (
	ErrSearchUnavailable  = errors.New("search service unavailable")
	ErrInvalidSearchQuery = errors.New("search query is invalid")
)
