package localctx

import (
	"context"
	"simpleforge/domain/client"
	"simpleforge/domain/generic"
	"testing"

	"github.com/google/uuid"
)

func testSetupContext(clientCtx clientContext, metadataCtx metadataContext) Context {
	return Context{
		ctx:             context.Background(),
		clientContext:   clientCtx,
		metadataContext: metadataCtx,
	}
}

func TestClientAndMetadatContexts(t *testing.T) {
	clientId := client.ClientId(uuid.New())

	tests := []struct {
		name          string
		valid         bool
		clientId      client.ClientId
		clientName    generic.Name
		metadataKey   string
		metadataValue any
	}{
		{
			name:          "valid_client_context",
			clientId:      clientId,
			clientName:    "simpleforge",
			metadataKey:   "locale",
			metadataValue: "en-US",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := testSetupContext(
				clientContext{
					clientId:   tt.clientId,
					clientName: tt.clientName,
				},
				metadataContext{
					metadata: map[string]any{tt.metadataKey: tt.metadataValue},
				},
			)

			fail := false
			if id, ok := GetClientId(ctx); id != tt.clientId || !ok {
				fail = true
			} else if name, ok := GetClientName(ctx); name != tt.clientName || !ok {
				fail = true
			}

			if fail {
				t.Fatalf("expected client and metadata contexts to be set")
			}
		})
	}
}
