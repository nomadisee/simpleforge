package localendpoint

import (
	"fmt"
	"net/http"
)

type Params struct {
	HTTP        *http.Request
	queryParams map[string]struct{}
}

func (p *Params) validateParam(str string) {
	if p.queryParams == nil {
		panicBadRequest(fmt.Errorf("missing filter param %q", str))
	}

	if _, ok := p.queryParams[str]; !ok {
		panicBadRequest(fmt.Errorf("missing filter param %q", str))
	}
}
