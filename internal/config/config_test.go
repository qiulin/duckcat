package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestQuackAttachPersistence(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "config.yaml")

	cfg := &Config{
		Attachs: []Attach{
			{
				Id:             1,
				Title:          "Quack Remote",
				Type:           "quack",
				Path:           "quack:db.example.com:9494",
				Alias:          "remote",
				Token:          "secret-token",
				SSLMode:        "http",
				SSLFingerprint: "AA:BB",
			},
			{
				Id:    2,
				Title: "Local",
				Type:  "duckdb",
				Path:  "data.db",
			},
		},
	}
	if err := Save(file, cfg); err != nil {
		t.Fatalf("Save: %v", err)
	}

	loaded, err := Load(file)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(loaded.Attachs) != 2 {
		t.Fatalf("loaded attachs = %+v", loaded.Attachs)
	}
	got := loaded.Attachs[0]
	if got.Token != "secret-token" || got.SSLMode != "http" || got.SSLFingerprint != "AA:BB" {
		t.Fatalf("Quack fields not persisted: %+v", got)
	}
	if loaded.Attachs[1].Token != "" || loaded.Attachs[1].SSLMode != "" || loaded.Attachs[1].SSLFingerprint != "" {
		t.Fatalf("plain attach unexpectedly gained Quack fields: %+v", loaded.Attachs[1])
	}

	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	text := string(data)
	if strings.Count(text, "token:") != 1 || strings.Count(text, "ssl_mode:") != 1 || strings.Count(text, "ssl_fingerprint:") != 1 {
		t.Fatalf("expected Quack fields only on Quack attach, config:\n%s", text)
	}
}
