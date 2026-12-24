package db

import (
	"strings"
	"testing"
)

func TestAttachSqlQuack(t *testing.T) {
	tests := []struct {
		name    string
		att     Attach
		want    string
		wantErr string
	}{
		{
			name: "duckdb file",
			att:  Attach{Type: "duckdb", Path: "data.db", Alias: "data", Readonly: true},
			want: `ATTACH 'data.db' AS "data" (TYPE 'duckdb', READ_ONLY)`,
		},
		{
			name: "quack token escapes single quotes",
			att:  Attach{Type: "quack", Path: "quack:localhost:9494", Alias: "remote", Token: "my 'secret'"},
			want: `ATTACH 'quack:localhost:9494' AS "remote" (TYPE 'quack', TOKEN 'my ''secret''')`,
		},
		{
			name: "quack full options",
			att: Attach{
				Type:           "quack",
				Path:           "quack:db.example.com",
				Alias:          "remote",
				Token:          "tok",
				SSLMode:        "http",
				SSLFingerprint: "AA:BB",
				Readonly:       true,
			},
			want: `ATTACH 'quack:db.example.com' AS "remote" (TYPE 'quack', TOKEN 'tok', DISABLE_SSL true, SSL_FINGERPRINT 'AA:BB', READ_ONLY)`,
		},
		{
			name: "quack forces https",
			att:  Attach{Type: "quack", Path: "quack:127.0.0.1:8443", Alias: "remote", SSLMode: "https"},
			want: `ATTACH 'quack:127.0.0.1:8443' AS "remote" (TYPE 'quack', DISABLE_SSL false)`,
		},
		{
			name: "quack options ignored for other types",
			att: Attach{
				Type:           "duckdb",
				Path:           "data.db",
				Token:          "ignored",
				SSLMode:        "http",
				SSLFingerprint: "AA:BB",
			},
			want: `ATTACH 'data.db' (TYPE 'duckdb')`,
		},
		{
			name:    "quack requires alias",
			att:     Attach{Type: "quack", Path: "quack:localhost"},
			wantErr: "alias is required",
		},
		{
			name:    "quack requires quack URI",
			att:     Attach{Type: "quack", Path: "localhost:9494", Alias: "remote"},
			wantErr: "quack: URI",
		},
		{
			name:    "quack rejects invalid ssl mode",
			att:     Attach{Type: "quack", Path: "quack:localhost", Alias: "remote", SSLMode: "maybe"},
			wantErr: "invalid Quack SSL mode",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := attachSql(tt.att)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("attachSql error = %v, want containing %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("attachSql error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("attachSql = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNormalizeQuackSSLMode(t *testing.T) {
	tests := map[string]string{
		"":       "",
		"auto":   "",
		" HTTP ": "http",
		"https":  "https",
		"HtTpS":  "https",
	}
	for in, want := range tests {
		got, err := NormalizeQuackSSLMode(in)
		if err != nil || got != want {
			t.Fatalf("NormalizeQuackSSLMode(%q) = %q, %v; want %q, nil", in, got, err, want)
		}
	}
	if _, err := NormalizeQuackSSLMode("ftp"); err == nil {
		t.Fatal("expected error for unsupported SSL mode")
	}
}
