package lendpoint

import (
	"errors"
	"simpleforge/locallib/lslice"
)

type Codec int

const (
	NoCodec = iota
	JSON    = iota
)

var (
	codecs = []Codec{JSON}
)

func (c *Codec) Default() {
	if *c == NoCodec {
		*c = JSON
	}
}

func (c *Codec) Validate() error {
	if !lslice.Has(codecs, *c) {
		return errors.New("codec is not supported")
	}

	return nil
}
