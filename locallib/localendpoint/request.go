package localendpoint

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/google/uuid"
)

type Request[T any] struct {
	params Params
	Body   T
}

func NewRequest[T any](r *http.Request, body T, queryParams map[string]struct{}) Request[T] {
	return Request[T]{
		params: Params{
			HTTP:        r,
			queryParams: queryParams,
		},
		Body: body,
	}
}

func (r *Request[T]) Params() Params {
	return r.params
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

func MustPathVariable[T any](params Params, name string) T {
	strResult := params.HTTP.PathValue(name)
	if strResult == "" {
		panicBadRequest(fmt.Errorf("missing path variable %q", name))
	}

	t, err := Decoder[T]()(strResult)
	if err != nil {
		panicBadRequest(fmt.Errorf("invalid path variable %q", name))
	}

	return t
}

func MustQueryParam[T any](params Params, name string) T {
	t := OptionalQueryParam[T](params, name)
	if t == nil {
		panicBadRequest(fmt.Errorf("missing filter param %q", name))
	}

	return *t
}

func OptionalQueryParam[T any](params Params, name string) *T {
	params.validateParam(name)

	strResult := params.HTTP.URL.Query().Get(name)
	if strResult == "" {
		return nil
	}

	t, err := Decoder[T]()(strResult)
	if err != nil {
		panicBadRequest(fmt.Errorf("invalid filter param %q", name))
	}

	return &t
}
