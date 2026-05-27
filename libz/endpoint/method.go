package endpoint

import (
	"errors"
	"net/http"
	"simpleforge/libz/slicez"
)

type Method string

const (
	POST = http.MethodPost
	GET  = http.MethodGet
)

var (
	methods = []Method{POST, GET}
)

func (m Method) Validate() error {
	if len(m) == 0 {
		return errors.New("method cannot be empty")
	}

	if !slicez.Has(methods, m) {
		return errors.New("method is not supported")
	}

	return nil
}

func (m Method) String() string {
	return string(m)
}
