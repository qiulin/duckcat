package attach

import (
	"duckcat/internal/config"
	"duckcat/internal/db"
	"testing"
)

func TestToDBAttachMapsQuackOptions(t *testing.T) {
	att := config.Attach{
		Id:             7,
		Title:          "Quack Remote",
		Type:           "quack",
		Path:           "quack:localhost:9494",
		Alias:          "remote",
		Manual:         true,
		Readonly:       true,
		Token:          "secret-token",
		SSLMode:        "http",
		SSLFingerprint: "AA:BB",
	}
	want := db.Attach{
		Id:             7,
		Title:          "Quack Remote",
		Type:           "quack",
		Path:           "quack:localhost:9494",
		Alias:          "remote",
		Manual:         true,
		Readonly:       true,
		Token:          "secret-token",
		SSLMode:        "http",
		SSLFingerprint: "AA:BB",
	}
	if got := toDBAttach(att); got != want {
		t.Fatalf("toDBAttach() = %+v, want %+v", got, want)
	}

	att.Token = "ignored"
	att.SSLMode = "http"
	att.SSLFingerprint = "AA:BB"
	att.Type = "duckdb"
	m := &Module{}
	m.OpenEdit(att)
	if m.Dialog.dbType != "duckdb" || m.Dialog.Token != "" || m.Dialog.SSLMode != "" || m.Dialog.SSLFingerprint != "" {
		t.Fatalf("duckdb edit dialog leaked Quack fields: %+v", m.Dialog)
	}
}

func TestOpenEditRestoresQuackFields(t *testing.T) {
	m := &Module{}
	m.OpenEdit(config.Attach{
		Id:             9,
		Title:          "Quack Remote",
		Type:           "quack",
		Path:           "quack:db.example.com:9494",
		Alias:          "remote",
		Token:          "secret-token",
		SSLMode:        "https",
		SSLFingerprint: "AA:BB",
	})
	d := m.Dialog
	if !d.Open || !d.Editing {
		t.Fatalf("expected open edit dialog, got %+v", d)
	}
	if d.dbType != "quack" || d.Token != "secret-token" || d.SSLMode != "https" || d.SSLFingerprint != "AA:BB" {
		t.Fatalf("unexpected Quack edit state: %+v", d)
	}
}
