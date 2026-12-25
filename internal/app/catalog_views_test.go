package app

import (
	"duckcat/internal/app/catalog"
	"duckcat/internal/db"
	"testing"
	"time"
)

func TestCatalogShowsAndDropsViewsInSchemaWithoutTables(t *testing.T) {
	h := newTestHarness(t)
	for _, sql := range []string{
		`CREATE SCHEMA duckcat.only_views`,
		`CREATE VIEW duckcat.only_views.active_view AS SELECT 1 AS id`,
	} {
		if _, err := h.app.DB.DB.Exec(sql); err != nil {
			t.Fatal(err)
		}
	}
	h.app.Catalog.Refresh()
	h.waitUntil(t, 3*time.Second, func() bool { return !h.app.Catalog.Loading })

	root := &h.app.Catalog.Databases[0]
	root.Open = true
	h.waitUntil(t, 3*time.Second, func() bool { return root.Loaded })
	var schema *catalog.Node
	for i := range root.Children {
		if root.Children[i].Label == "only_views" {
			schema = &root.Children[i]
			break
		}
	}
	if schema == nil {
		t.Fatal("missing only_views schema")
	}
	schema.Open = true
	h.waitUntil(t, 3*time.Second, func() bool { _, ok := h.tester.Find("active_view"); return ok })
	for i := range schema.Children {
		node := &schema.Children[i]
		if node.Label == "active_view" {
			if node.Type != "view" {
				t.Fatalf("expected view node, got %q", node.Type)
			}
			if _, ok := node.Value.(db.View); !ok {
				t.Fatalf("expected db.View value, got %T", node.Value)
			}
		}
	}

	if err := h.tester.RightClick("active_view"); err != nil {
		t.Fatal(err)
	}
	if err := h.tester.Click("DROP View…"); err != nil {
		t.Fatal(err)
	}
	h.pump()
	if !h.tester.HasText(`DROP VIEW "duckcat"."only_views"."active_view";`) {
		t.Fatal("confirmation did not identify the qualified view")
	}
	if err := h.tester.Click("Confirm Drop View"); err != nil {
		t.Fatal(err)
	}
	h.waitUntil(t, 3*time.Second, func() bool { return !h.app.Catalog.Busy && !h.app.Catalog.Loading })
	views, err := h.app.DB.GetViews("duckcat", "only_views")
	if err != nil || len(views) != 0 {
		t.Fatalf("view was not dropped: %+v, %v", views, err)
	}
}
