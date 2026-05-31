package localcontrolflow

func Must[This, Params, Return any](
	fn func(this This, params Params) (Return, error),
	this This,
	params Params,
	errorProvider func(err error) error,
) Return {
	r, err := fn(this, params)
	if err != nil {
		panic(errorProvider(err))
	}
	return r
}
