package main

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	"github.com/tesseral-labs/tesseral/internal/dbconn"
)

func TestBackgroundWorkerConfigLoggingStripsCredentials(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{}))
	previous := slog.Default()
	slog.SetDefault(logger)
	t.Cleanup(func() {
		slog.SetDefault(previous)
	})

	config := backgroundWorkerConfig{
		DB: dbconn.Config{DSN: "postgres://user:SuperSecret123@127.0.0.1:5432/postgres"},
	}

	logBackgroundWorkerConfig(config)

	output := buf.String()
	if strings.Contains(output, "SuperSecret123") {
		t.Fatalf("expected password to be redacted from logs, got %q", output)
	}
}
