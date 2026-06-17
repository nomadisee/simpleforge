package command

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"simpleforge/cmd/simpleforge/store"
)

func TestValidateApiKeyBulkArgsSingleTenant(t *testing.T) {
	if err := validateApiKeyBulkArgs([]string{"simpleforge"}, false, false); err != nil {
		t.Fatalf("expected valid single tenant args, got %v", err)
	}
}

func TestValidateApiKeyBulkArgsRequiresTenantWithoutAllTenants(t *testing.T) {
	err := validateApiKeyBulkArgs(nil, false, false)
	if err == nil || !strings.Contains(err.Error(), "tenant is required") {
		t.Fatalf("expected tenant required error, got %v", err)
	}
}

func TestValidateApiKeyBulkArgsRejectsTenantWithAllTenants(t *testing.T) {
	err := validateApiKeyBulkArgs([]string{"simpleforge"}, true, true)
	if err == nil || !strings.Contains(err.Error(), "cannot specify tenant") {
		t.Fatalf("expected cannot specify tenant error, got %v", err)
	}
}

func TestValidateApiKeyBulkArgsRequiresConfirmWithAllTenants(t *testing.T) {
	err := validateApiKeyBulkArgs(nil, true, false)
	if err == nil || !strings.Contains(err.Error(), "--confirm is required") {
		t.Fatalf("expected confirm required error, got %v", err)
	}
}

func TestValidateApiKeyBulkArgsRejectsConfirmWithoutAllTenants(t *testing.T) {
	err := validateApiKeyBulkArgs([]string{"simpleforge"}, false, true)
	if err == nil || !strings.Contains(err.Error(), "--confirm is only valid") {
		t.Fatalf("expected confirm invalid error, got %v", err)
	}
}

func TestValidateApiKeyBulkArgsAllowsConfirmedAllTenants(t *testing.T) {
	if err := validateApiKeyBulkArgs(nil, true, true); err != nil {
		t.Fatalf("expected valid confirmed all-tenants args, got %v", err)
	}
}

func TestGenerateApiKeyShapeAndHashInvariant(t *testing.T) {
	key, err := generateApiKey()
	if err != nil {
		t.Fatalf("generateApiKey returned error: %v", err)
	}

	if !strings.HasPrefix(key.Prefix, "sf_live_") {
		t.Fatalf("expected sf_live_ prefix, got %q", key.Prefix)
	}
	if !strings.HasPrefix(key.Raw, key.Prefix+"_") {
		t.Fatalf("expected raw key to include prefix, raw=%q prefix=%q", key.Raw, key.Prefix)
	}
	if key.Hash == "" {
		t.Fatal("expected non-empty hash")
	}
	if strings.Contains(key.Hash, key.Raw) || strings.Contains(key.Hash, key.Prefix) {
		t.Fatalf("hash should not expose raw key or prefix: hash=%q", key.Hash)
	}
}

func TestGenerateApiKeyProducesDifferentKeys(t *testing.T) {
	first, err := generateApiKey()
	if err != nil {
		t.Fatalf("generateApiKey first returned error: %v", err)
	}
	second, err := generateApiKey()
	if err != nil {
		t.Fatalf("generateApiKey second returned error: %v", err)
	}

	if first.Raw == second.Raw || first.Prefix == second.Prefix || first.Hash == second.Hash {
		t.Fatalf("expected generated keys to differ, first=%#v second=%#v", first, second)
	}
}

func TestPrintApiKeyStatusesShowsPrefixOnly(t *testing.T) {
	createdAt := time.Date(2026, 6, 17, 12, 0, 0, 0, time.UTC)

	out := captureCommandStdout(t, func() {
		printApiKeyStatuses([]store.ApiKeyStatus{
			{
				TenantId:  "tenant-1",
				Tenant:    "simpleforge",
				HasActive: true,
				KeyPrefix: "sf_live_ABC",
				CreatedAt: &createdAt,
			},
		})
	})

	if !strings.Contains(out, "simpleforge") || !strings.Contains(out, "status: active") || !strings.Contains(out, "key prefix: sf_live_ABC") {
		t.Fatalf("unexpected status output: %s", out)
	}
	if strings.Contains(out, "key hash") || strings.Contains(out, "secret") {
		t.Fatalf("status output should not expose secrets: %s", out)
	}
}

func TestPrintApiKeyStatusesShowsMissing(t *testing.T) {
	out := captureCommandStdout(t, func() {
		printApiKeyStatuses([]store.ApiKeyStatus{
			{
				TenantId:  "tenant-2",
				Tenant:    "whip",
				HasActive: false,
			},
		})
	})

	if !strings.Contains(out, "whip") || !strings.Contains(out, "status: missing") {
		t.Fatalf("unexpected missing status output: %s", out)
	}
	if strings.Contains(out, "key prefix") {
		t.Fatalf("missing key status should not print a key prefix: %s", out)
	}
}

func TestPrintApiKeyBulkResultListsCreatedAndSkipped(t *testing.T) {
	out := captureCommandStdout(t, func() {
		printApiKeyBulkResult(
			"Created",
			[]string{"simpleforge: sf_live_ABC_secret"},
			"Skipped",
			[]string{"whip: already has active API key"},
		)
	})

	for _, expected := range []string{
		"Created:",
		"simpleforge: sf_live_ABC_secret",
		"Skipped:",
		"whip: already has active API key",
		"WARNING: Created and rotated keys will not be shown again.",
	} {
		if !strings.Contains(out, expected) {
			t.Fatalf("expected output to contain %q, got: %s", expected, out)
		}
	}
}

func captureCommandStdout(t *testing.T, fn func()) string {
	t.Helper()

	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	os.Stdout = w

	fn()

	if err := w.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}
	os.Stdout = old

	var buf bytes.Buffer
	if _, err := io.Copy(&buf, r); err != nil {
		t.Fatalf("read stdout: %v", err)
	}
	if err := r.Close(); err != nil {
		t.Fatalf("close reader: %v", err)
	}

	return buf.String()
}
