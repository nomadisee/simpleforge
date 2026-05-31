package localendpoint

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/google/uuid"
)

type Request[T any] struct {
	HTTP *http.Request
	Body T
}

func NewRequest[T any](r *http.Request, body T, config Config) Request[T] {
	return Request[T]{HTTP: r, Body: body}
}

func Decoder[T any]() func(string) (T, error) {
	var zero T

	switch any(zero).(type) {
	case string:
		return func(str string) (T, error) {
			return any(str).(T), nil
		}

	case int:
		return func(str string) (T, error) {
			i, err := strconv.Atoi(str)
			return any(i).(T), err
		}

	case uuid.UUID:
		return func(str string) (T, error) {
			id, err := uuid.Parse(str)
			return any(id).(T), err
		}

	default:
		panicBadRequest(fmt.Errorf("unsupported type %T for decoder", zero))
	}

	return nil
}

func MustPathVariable[T any](r *http.Request, name string) T {
	strResult := r.PathValue(name)
	if strResult == "" {
		panicBadRequest(fmt.Errorf("missing path variable %q", name))
	}

	t, err := Decoder[T]()(strResult)
	if err != nil {
		panicBadRequest(err)
	}

	return t
}

func MustQueryParam[T any](r *http.Request, name string) T {
	t := OptionalQueryParam[T](r, name)
	if t == nil {
		panicBadRequest(fmt.Errorf("missing query param %q", name))
	}

	return *t
}

func OptionalQueryParam[T any](r *http.Request, name string) *T {
	strResult := r.URL.Query().Get(name)
	if strResult == "" {
		return nil
	}

	t, err := Decoder[T]()(strResult)
	if err != nil {
		panicBadRequest(err)
	}

	return &t
}
