package store

import (
	"testing"
)

func TestCatalogSessions(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.UpsertCatalogSession("sess-1", "tab-1", "Alpha"); err != nil {
		t.Fatal(err)
	}
	if err := s.UpsertCatalogSession("sess-1", "tab-1", "Alpha2"); err != nil {
		t.Fatal(err)
	}
	list, err := s.ListCatalogSessions()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].Title != "Alpha2" {
		t.Fatalf("list = %+v", list)
	}
	if list[0].Folded {
		t.Fatal("should not be folded")
	}
	if err := s.FoldSession("sess-1"); err != nil {
		t.Fatal(err)
	}
	folded, err := s.ListFoldedSessions()
	if err != nil || len(folded) != 1 || folded[0] != "sess-1" {
		t.Fatalf("folded = %v, err = %v", folded, err)
	}
	list, _ = s.ListCatalogSessions()
	if !list[0].Folded {
		t.Fatal("should be folded")
	}
	if err := s.UnfoldSession("sess-1"); err != nil {
		t.Fatal(err)
	}
	folded, _ = s.ListFoldedSessions()
	if len(folded) != 0 {
		t.Fatalf("unfold failed: %v", folded)
	}
}