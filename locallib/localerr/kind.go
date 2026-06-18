package localerr

import (
	"net/http"
)

type Kind string

func (k Kind) Status() int {
	definition, ok := definitions[k]
	if !ok || definition.Status == 0 {
		return http.StatusInternalServerError
	}

	return definition.Status
}

func (k Kind) Message(message string) string {
	if message != "" {
		return message
	}

	definition, ok := definitions[k]
	if !ok || definition.DefaultMessage == "" {
		return "something went wrong"
	}

	return definition.DefaultMessage
}

func (k Kind) Suggestion(suggestion string) string {
	if suggestion != "" {
		return suggestion
	}

	definition, ok := definitions[k]
	if !ok && definition.DefaultMessage == "" {
		return "no suggestion available"
	}

	return definition.DefaultMessage
}
