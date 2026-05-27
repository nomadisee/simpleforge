package localendpoint

import "errors"

type Path string

func (p Path) Validate() error {
	if len(p) == 0 {
		return errors.New("path cannot be empty")
	}

	return nil
}

func (p Path) String() string {
	return string(p)
}
