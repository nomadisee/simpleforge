package localendpoint

import (
	"errors"
	"net/http"
	"simpleforge/locallib/localslice"
)

type Method string

const (
	POST = http.MethodPost
	GET  = http.MethodGet
	PUT  = http.MethodPut
)

var (
	methods = []Method{POST, GET, PUT}
)

func (m Method) Validate() error {
	if len(m) == 0 {
		return errors.New("method cannot be empty")
	}

	if !localslice.Has(methods, m) {
		return errors.New("method is not supported")
	}

	return nil
}

func (m Method) String() string {
	return string(m)
}
