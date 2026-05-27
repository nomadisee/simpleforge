package endpoint

import "simpleforge/libz/data"

type Config struct {
	Path   Path
	Method Method
	Codec  Codec
}

func (c *Config) Validate() error {
	// Defaulting

	defaulters := []data.Defaulter{&c.Codec}

	for _, d := range defaulters {
		d.Default()
	}

	// Validating

	validators := []data.Validator{c.Path, c.Method, &c.Codec}

	for _, v := range validators {
		if err := v.Validate(); err != nil {
			return err
		}
	}

	return nil
}
