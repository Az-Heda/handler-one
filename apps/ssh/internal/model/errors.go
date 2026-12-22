package model

import "errors"

// Errors that a repository returns. Other packages test them with errors.Is.
var (
	ErrNotFound      = errors.New("not found")
	ErrDuplicateName = errors.New("a connection with this name already exists")
)
