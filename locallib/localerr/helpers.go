package localerr

func BadRequest(message string) Error {
	return New(KindBadRequest, KindBadRequest.Message(message))
}

func NotFound(message string) Error {
	return New(KindNotFound, KindNotFound.Message(message))
}

func Conflict(message string) Error {
	return New(KindConflict, KindConflict.Message(message))
}

func Internal(err error) Error {
	return Wrap(KindInternal, KindInternal.Message(""), err)
}
