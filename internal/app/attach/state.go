package attach

import (
	"duckcat/internal/app/catalog"
	"duckcat/internal/app/host"
	"strings"
)

var attachTypes = []string{"duckdb", "sqlite", "postgres", "mysql", "quack"}

var quackSSLModeValues = []string{"", "http", "https"}
var quackSSLModeLabels = []string{"Auto", "HTTP", "HTTPS"}

func quackSSLModeIndex(mode string) int {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "http":
		return 1
	case "https":
		return 2
	default:
		return 0
	}
}

type DialogState struct {
	Open           bool
	Editing        bool
	Removing       bool
	id             int64
	Title          string
	dbType         string
	Path           string
	Alias          string
	Manual         bool
	readonly       bool
	Token          string
	SSLMode        string
	SSLFingerprint string
	busy           bool
	Err            error
}

// Module owns the saved attach dialog and connection actions. Catalog is read
// for connection status; OnCatalogChanged asks the shell to refresh metadata.
type Module struct {
	*host.Host
	Catalog          *catalog.Module
	Dialog           DialogState
	BusyID           int64
	OnCatalogChanged func()
}
