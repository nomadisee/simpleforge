package locallog

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"os"
	"simpleforge/locallib/localctx"
	"strings"
	"testing"
	"time"
)

func TestFmtLoggerEnabledUsesConfiguredLevels(t *testing.T) {
	logger := NewFmtLogger(false, map[slog.Level]struct{}{slog.LevelInfo: {}})

	if !logger.Enabled(context.Background(), slog.LevelInfo) {
		t.Fatalf("Enabled(info) = false, want true")
	}
	if logger.Enabled(context.Background(), slog.LevelDebug) {
		t.Fatalf("Enabled(debug) = true, want false")
	}
}

func TestEnabledForContextClonesLoggerWithNewLevels(t *testing.T) {
	logger := NewFmtLogger(false, map[slog.Level]struct{}{slog.LevelInfo: {}})
	ctx := logger.EnabledForContext(context.Background(), map[slog.Level]struct{}{slog.LevelDebug: {}})

	stored, ok := ctx.Value(localctx.LoggerKey{}).(*FmtLogger)
	if !ok {
		t.Fatalf("context did not contain *FmtLogger")
	}
	if !stored.Enabled(ctx, slog.LevelDebug) {
		t.Fatalf("stored logger was not enabled for debug")
	}
	if stored.Enabled(ctx, slog.LevelInfo) {
		t.Fatalf("stored logger inherited original info level")
	}
}

func TestFmtLoggerWritesJSONWithFlattenedGroupsAndResolvedValues(t *testing.T) {
	logger := NewFmtLogger(false, map[slog.Level]struct{}{slog.LevelInfo: {}})
	handler := logger.WithGroup("request").WithAttrs([]slog.Attr{slog.String("id", "abc")})
	record := slog.NewRecord(time.Date(2026, 6, 19, 1, 2, 3, 4, time.FixedZone("UTC-5", -5*60*60)), slog.LevelInfo, "handled", 0)
	record.AddAttrs(slog.Int("status", 200), slog.Group("user", slog.String("name", "Ada")))

	out := captureStdout(t, func() {
		if err := handler.Handle(context.Background(), record); err != nil {
			t.Fatalf("Handle() error = %v", err)
		}
	})

	var fields map[string]any
	if err := json.Unmarshal([]byte(out), &fields); err != nil {
		t.Fatalf("logger output was not JSON: %v\n%s", err, out)
	}
	if fields["message"] != "handled" || fields["level"] != "info" {
		t.Fatalf("base fields = %#v", fields)
	}
	if fields["request.id"] != "abc" {
		t.Fatalf("request.id = %#v, want abc", fields["request.id"])
	}
	if fields["request.status"].(float64) != 200 {
		t.Fatalf("request.status = %#v, want 200", fields["request.status"])
	}
	if fields["request.user.name"] != "Ada" {
		t.Fatalf("request.user.name = %#v, want Ada", fields["request.user.name"])
	}
}

func TestFmtLoggerPrettyOutputIsStableAndQuoted(t *testing.T) {
	logger := NewFmtLogger(true, map[slog.Level]struct{}{slog.LevelInfo: {}})
	record := slog.NewRecord(time.Date(2026, 6, 19, 1, 2, 3, 0, time.UTC), slog.LevelInfo, "hello world", 0)
	record.AddAttrs(slog.String("quote", `a "quoted" value`), slog.Bool("ok", true))

	out := captureStdout(t, func() {
		if err := logger.Handle(context.Background(), record); err != nil {
			t.Fatalf("Handle() error = %v", err)
		}
	})

	for _, want := range []string{`level: "info"`, `message: "hello world"`, `ok: true`, `quote: "a \"quoted\" value"`} {
		if !strings.Contains(out, want) {
			t.Fatalf("pretty output missing %q:\n%s", want, out)
		}
	}
}

func TestFmtLoggerWithGroupEmptyNameReturnsSameHandler(t *testing.T) {
	logger := NewFmtLogger(false, nil)
	if got := logger.WithGroup(""); got != logger {
		t.Fatalf("WithGroup(empty) returned different handler")
	}
}

func TestAttrValueCoversSupportedScalarKinds(t *testing.T) {
	when := time.Date(2026, 6, 19, 1, 2, 3, 0, time.UTC)
	tests := []struct {
		name  string
		value slog.Value
		want  any
	}{
		{"bool", slog.BoolValue(true), true},
		{"duration", slog.DurationValue(2 * time.Second), "2s"},
		{"float", slog.Float64Value(1.5), 1.5},
		{"int", slog.Int64Value(12), int64(12)},
		{"string", slog.StringValue("Ada"), "Ada"},
		{"time", slog.TimeValue(when), "2026-06-19T01:02:03Z"},
		{"uint", slog.Uint64Value(9), uint64(9)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := attrValue(tt.value); got != tt.want {
				t.Fatalf("attrValue() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestJoinKey(t *testing.T) {
	if got := joinKey(nil, "message"); got != "message" {
		t.Fatalf("joinKey() = %q, want message", got)
	}
	if got := joinKey([]string{"request", "user"}, "id"); got != "request.user.id" {
		t.Fatalf("joinKey() = %q, want request.user.id", got)
	}
}

func TestYamlScalarFormatsValuesSafely(t *testing.T) {
	tests := []struct {
		value any
		want  string
	}{
		{nil, "null"},
		{true, "true"},
		{int64(12), "12"},
		{1.25, "1.25"},
		{"hello world", `"hello world"`},
		{map[string]int{"a": 1}, `{"a":1}`},
	}
	for _, tt := range tests {
		if got := yamlScalar(tt.value); got != tt.want {
			t.Fatalf("yamlScalar(%#v) = %q, want %q", tt.value, got, tt.want)
		}
	}
}

func TestCloneHelpersReturnIndependentCopies(t *testing.T) {
	attrs := []slog.Attr{slog.String("name", "Ada")}
	clonedAttrs := cloneAttrs(attrs)
	clonedAttrs[0] = slog.String("name", "Grace")
	if attrs[0].Value.String() != "Ada" {
		t.Fatalf("cloneAttrs did not return independent slice")
	}

	stringsValue := []string{"a"}
	clonedStrings := cloneStrings(stringsValue)
	clonedStrings[0] = "b"
	if stringsValue[0] != "a" {
		t.Fatalf("cloneStrings did not return independent slice")
	}
}

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("Pipe error = %v", err)
	}
	os.Stdout = w

	fn()

	if err := w.Close(); err != nil {
		t.Fatalf("Close writer error = %v", err)
	}
	os.Stdout = old
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("ReadAll error = %v", err)
	}
	return string(out)
}
