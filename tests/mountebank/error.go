package mountebank

import "errors"

var (
	ErrCreated = errors.New("problem with created stubs")
	ErrDeleted = errors.New("problem with deleted server")
)
