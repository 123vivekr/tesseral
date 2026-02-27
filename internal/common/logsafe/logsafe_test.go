package logsafe

import (
	"strings"
	"testing"
)

func TestSanitizeDatabaseDSN_RedactsPassword(t *testing.T) {
	dsn := "postgres://user:SuperSecret123@localhost:5432/postgres"

	got := SanitizeDatabaseDSN(dsn)

	if got == dsn {
		t.Fatalf("expected redacted DSN to differ from original")
	}
	if strings.Contains(got, "SuperSecret123") {
		t.Fatalf("expected password to be redacted, got %q", got)
	}
}

func TestSanitizeDatabaseDSN_UserOnly(t *testing.T) {
	dsn := "postgres://user@localhost:5432/postgres"

	got := SanitizeDatabaseDSN(dsn)

	if got != dsn {
		t.Fatalf("expected DSN without password to remain unchanged, got %q", got)
	}
}

func TestSanitizeDatabaseDSN_NoUserInfo(t *testing.T) {
	dsn := "postgres://localhost:5432/postgres"

	got := SanitizeDatabaseDSN(dsn)

	if got != dsn {
		t.Fatalf("expected DSN without user info to remain unchanged, got %q", got)
	}
}

func TestSanitizeDatabaseDSN_InvalidInput(t *testing.T) {
	cases := []string{
		"",
		"postgres://user:%zz@localhost:5432/postgres",
	}

	for _, dsn := range cases {
		got := SanitizeDatabaseDSN(dsn)
		if got != redactedPlaceholder {
			t.Fatalf("expected redacted placeholder for %q, got %q", dsn, got)
		}
	}
}
