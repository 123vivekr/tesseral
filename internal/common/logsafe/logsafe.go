package logsafe

import (
	"net/url"

	"github.com/tesseral-labs/tesseral/internal/dbconn"
)

const redactedPlaceholder = "<redacted>"

// SanitizeDatabaseDSN returns a redacted DSN suitable for logging.
func SanitizeDatabaseDSN(dsn string) string {
	if dsn == "" {
		return redactedPlaceholder
	}

	parsed, err := url.Parse(dsn)
	if err != nil || parsed == nil {
		return redactedPlaceholder
	}

	return parsed.Redacted()
}

// SanitizeDBConfig clones config and redacts any embedded DSN credentials.
func SanitizeDBConfig(config dbconn.Config) dbconn.Config {
	sanitized := config
	sanitized.DSN = SanitizeDatabaseDSN(config.DSN)
	return sanitized
}
