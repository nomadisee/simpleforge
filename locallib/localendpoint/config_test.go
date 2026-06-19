package localendpoint

import (
	"context"
	"testing"
)

func TestHandlerConfigValidateDefaultsCodecAndAcceptsValidConfig(t *testing.T) {
	cfg := HandlerConfig[struct{}, struct{}]{
		Path:   "/health",
		Method: GET,
		Handler: func(context.Context, Request[struct{}]) (struct{}, error) {
			return struct{}{}, nil
		},
	}

	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
	if cfg.Codec != JSON {
		t.Fatalf("Codec = %v, want JSON default", cfg.Codec)
	}
}

func TestHandlerConfigValidateRejectsInvalidPathMethodAndCodec(t *testing.T) {
	tests := []struct {
		name string
		cfg  HandlerConfig[struct{}, struct{}]
	}{
		{name: "path", cfg: HandlerConfig[struct{}, struct{}]{Path: "", Method: GET, Codec: JSON}},
		{name: "method", cfg: HandlerConfig[struct{}, struct{}]{Path: "/ok", Method: "PATCH", Codec: JSON}},
		{name: "codec", cfg: HandlerConfig[struct{}, struct{}]{Path: "/ok", Method: GET, Codec: Codec(99)}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.cfg.Validate(); err == nil {
				t.Fatalf("Validate() error = nil, want error")
			}
		})
	}
}

func TestWithQueryParamsReturnsCopyWithAllowedQueryParams(t *testing.T) {
	base := HandlerConfig[struct{}, struct{}]{Path: "/ok", Method: GET, Codec: JSON}
	withParams := base.WithQueryParams("name", "page")

	if len(base.getQueryParams()) != 0 {
		t.Fatalf("base config was mutated")
	}
	params := withParams.getQueryParams()
	if _, ok := params["name"]; !ok {
		t.Fatalf("query params missing name: %#v", params)
	}
	if _, ok := params["page"]; !ok {
		t.Fatalf("query params missing page: %#v", params)
	}
}
