package localerr

import "fmt"

func MethodNotAllowed(message, suggestion string) Error {
	return New(KindMethodNotAllowed, KindMethodNotAllowed.Message(message), KindMethodNotAllowed.Suggestion(suggestion))
}

func BadRequest(message, suggestion string) Error {
	return New(KindBadRequest, KindBadRequest.Message(message), KindBadRequest.Suggestion(suggestion))
}

func NotFound(message, suggestion string) Error {
	return New(KindNotFound, KindNotFound.Message(message), KindNotFound.Suggestion(suggestion))
}

func NotFoundf(message, suggestion string, args ...any) Error {
	return New(KindNotFound, KindNotFound.Message(fmt.Sprintf(message, args...)), KindNotFound.Suggestion(suggestion))
}

func Conflictf(message, suggestion string, args ...any) Error {
	return New(KindConflict, KindConflict.Message(fmt.Sprintf(message, args...)), KindConflict.Suggestion(suggestion))
}

func Conflict(message, suggestion string) Error {
	return New(KindConflict, KindConflict.Message(message), KindConflict.Suggestion(suggestion))
}

func Internal(err error) Error {
	return Wrap(KindInternal, KindInternal.Message(""), KindInternal.Suggestion(""), err)
}

func Validationf(message, suggestion string, args ...any) Error {
	return New(KindValidation, KindValidation.Message(fmt.Sprintf(message, args...)), KindValidation.Suggestion(suggestion))
}

func Validation(message, suggestion string) Error {
	return New(KindValidation, KindValidation.Message(message), KindValidation.Suggestion(suggestion))
}

func Unauthorized(message, suggestion string) Error {
	return New(KindUnauthorized, KindUnauthorized.Message(message), KindUnauthorized.Suggestion(suggestion))
}
