package locallog

import (
	"context"
	"log/slog"
	"testing"
)

func TestWithFmtLoggerInstallsUsableUniversalAndDomainLoggers(t *testing.T) {
	ctx := WithFmtLogger(context.Background(), false, map[slog.Level]struct{}{slog.LevelInfo: {}})

	logger := UniversalLogger(ctx)
	if logger == nil {
		t.Fatalf("UniversalLogger returned nil")
	}

	domainLogger := AppLogger(ctx, "leaderboard", "test")
	if domainLogger == nil {
		t.Fatalf("AppLogger returned nil")
	}

	if !logger.Enabled(ctx, slog.LevelInfo) {
		t.Fatalf("logger was not enabled for info")
	}
	if logger.Enabled(ctx, slog.LevelDebug) {
		t.Fatalf("logger was enabled for debug, want disabled")
	}
}
