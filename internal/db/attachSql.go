package db

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
)

// QuoteStringLiteral escapes a SQL single-quoted string literal.
func QuoteStringLiteral(value string) string {
	return `'` + strings.ReplaceAll(value, `'`, `''`) + `'`
}

// QuoteIdentifier escapes a SQL double-quoted identifier.
func QuoteIdentifier(identifier string) string {
	return `"` + strings.ReplaceAll(identifier, `"`, `""`) + `"`
}

func quoteStringLiteral(value string) string   { return QuoteStringLiteral(value) }
func quoteIdentifier(identifier string) string { return QuoteIdentifier(identifier) }

// ResolveAttachAlias returns the effective DuckDB database alias for an Attach entry.
func ResolveAttachAlias(data Attach) string {
	if alias := strings.TrimSpace(data.Alias); alias != "" {
		return alias
	}
	attachType := strings.ToLower(strings.TrimSpace(data.Type))
	if attachType != "" && attachType != "duckdb" {
		return ""
	}
	p := strings.TrimSpace(data.Path)
	if p == "" || p == ":memory:" {
		return "memory"
	}
	base := filepath.Base(p)
	ext := filepath.Ext(base)
	return strings.TrimSuffix(base, ext)
}

// NormalizeQuackSSLMode returns the canonical Quack transport mode: "" for
// auto (DuckDB's local/remote default), "http" for plain HTTP, or "https".
func NormalizeQuackSSLMode(mode string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "", "auto":
		return "", nil
	case "http":
		return "http", nil
	case "https":
		return "https", nil
	default:
		return "", fmt.Errorf("invalid Quack SSL mode %q (use auto, http, or https)", mode)
	}
}

// ValidateQuackURI checks that path uses the quack: URI scheme.
func ValidateQuackURI(path string) error {
	if !strings.HasPrefix(strings.ToLower(strings.TrimSpace(path)), "quack:") {
		return errors.New("Quack path must be a quack: URI (e.g. quack:localhost:9494)")
	}
	return nil
}

func attachSql(data Attach) (string, error) {
	if strings.TrimSpace(data.Path) == "" {
		return "", errors.New("attach path is required")
	}

	attachType := strings.ToLower(strings.TrimSpace(data.Type))
	if attachType == "" {
		attachType = "duckdb"
	}
	if attachType == "quack" {
		if err := ValidateQuackURI(data.Path); err != nil {
			return "", err
		}
	}

	chunks := []string{
		"ATTACH",
		quoteStringLiteral(data.Path),
	}

	alias := strings.TrimSpace(data.Alias)
	if attachType != "duckdb" && alias == "" {
		return "", fmt.Errorf("alias is required for attach type %q", attachType)
	}
	if alias != "" {
		chunks = append(chunks, "AS", quoteIdentifier(alias))
	}

	options := []string{"TYPE " + quoteStringLiteral(attachType)}

	if attachType == "quack" {
		if token := strings.TrimSpace(data.Token); token != "" {
			options = append(options, "TOKEN "+quoteStringLiteral(token))
		}
		sslMode, err := NormalizeQuackSSLMode(data.SSLMode)
		if err != nil {
			return "", err
		}
		switch sslMode {
		case "http":
			options = append(options, "DISABLE_SSL true")
		case "https":
			options = append(options, "DISABLE_SSL false")
		}
		if fingerprint := strings.TrimSpace(data.SSLFingerprint); fingerprint != "" {
			options = append(options, "SSL_FINGERPRINT "+quoteStringLiteral(fingerprint))
		}
	}

	if data.Readonly {
		options = append(options, "READ_ONLY")
	}
	if len(options) > 0 {
		chunks = append(chunks, "("+strings.Join(options, ", ")+")")
	}

	return strings.Join(chunks, " "), nil
}

func detachSql(alias string) (string, error) {
	alias = strings.TrimSpace(alias)
	if alias == "" {
		return "", errors.New("detach alias is required")
	}
	return "DETACH IF EXISTS " + quoteIdentifier(alias), nil
}
