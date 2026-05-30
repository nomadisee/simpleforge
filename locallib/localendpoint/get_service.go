package localendpoint

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/google/uuid"
)

func StringDecoder(str string) (string, error) {
	return str, nil
}

func IntDecoder(intString string) (int, error) {
	return strconv.Atoi(intString)
}

func UuidDecoder(uuidString string) (uuid.UUID, error) {
	return uuid.Parse(uuidString)
}

func PathVariable[T any](request *http.Request, name string, decoder func(string) (T, error)) (T, error) {
	var zero T

	strResult := request.PathValue(name)
	if strResult == "" {
		return zero, errors.New(fmt.Sprintf("missing path variable %q", name))
	}

	return decoder(strResult)
}
