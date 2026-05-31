package localerr

import (
	"errors"
)

type Error struct {
	Kind    Kind
	Message string
	Err     error
}

func (e Error) Error() string {
	if e.Err != nil {
		return e.Err.Error()
	}

	return e.Message
}

func (e Error) Unwrap() error {
	return e.Err
}

func New(kind Kind, message string) Error {
	return Error{
		Kind:    kind,
		Message: message,
	}
}

func Wrap(kind Kind, message string, err error) Error {
	return Error{
		Kind:    kind,
		Message: message,
		Err:     err,
	}
}

func Is(err error, kind Kind) bool {
	var localErr Error
	return errors.As(err, &localErr) && localErr.Kind == kind
}
