package localerr

import "fmt"

func MethodNotAllowed(message string) Error {
	return New(KindMethodNotAllowed, KindMethodNotAllowed.Message(message))
}

func BadRequest(message string) Error {
	return New(KindBadRequest, KindBadRequest.Message(message))
}

func NotFound(message string) Error {
	return New(KindNotFound, KindNotFound.Message(message))
}

func NotFoundf(message string, args ...any) Error {
	return New(KindNotFound, KindNotFound.Message(fmt.Sprintf(message, args...)))
}

func Conflictf(message string, args ...any) Error {
	return New(KindConflict, KindConflict.Message(fmt.Sprintf(message, args...)))
}

func Conflict(message string) Error {
	return New(KindConflict, KindConflict.Message(message))
}

func Internal(err error) Error {
	return Wrap(KindInternal, KindInternal.Message(""), err)
}

func Validationf(message string, args ...any) Error {
	return New(KindValidation, KindValidation.Message(fmt.Sprintf(message, args...)))
}

func Validation(message string) Error {
	return New(KindValidation, KindValidation.Message(message))
}

func Unauthorized(message string) Error {
	return New(KindUnauthorized, KindUnauthorized.Message(message))
}
