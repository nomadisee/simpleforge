package localerr

import (
	"errors"
	"net/http"
)

type Error struct {
	Kind       Kind
	Message    string
	Suggestion string
	Err        error
}

func (e Error) Error() string {
	return e.Message
}

func (e Error) Unwrap() error {
	return e.Err
}

func New(kind Kind, message string, suggestion string) Error {
	return Error{
		Kind:       kind,
		Message:    message,
		Suggestion: suggestion,
	}
}

func Wrap(kind Kind, message string, suggestion string, err error) Error {
	return Error{
		Kind:       kind,
		Message:    message,
		Suggestion: suggestion,
		Err:        err,
	}
}

func Is(err error, kind Kind) bool {
	var localErr Error
	return errors.As(err, &localErr) && localErr.Kind == kind
}

func HttpDefinition(err error) (int, string) {
	var localErr Error
	var definition Definition
	var ok bool

	if errors.As(err, &localErr) {
		definition, ok = definitions[localErr.Kind]
		if !ok {
			return http.StatusInternalServerError, "something went wrong"
		}
	}

	return definition.Status, http.StatusText(definition.Status)
}
