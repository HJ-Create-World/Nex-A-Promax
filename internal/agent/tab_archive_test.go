package agent

import (
	"testing"
)

type fakeArchiver struct {
	upserted [][3]string
	folded   []string
}

func (f *fakeArchiver) UpsertCatalogSession(sessionID, tabID, title string) error {
	f.upserted = append(f.upserted, [3]string{sessionID, tabID, title})
	return nil
}

func (f *fakeArchiver) FoldSession(sessionID string) error {
	f.folded = append(f.folded, sessionID)
	return nil
}

func TestCloseTabArchives(t *testing.T) {
	dir := t.TempDir()
	m, err := NewManager(dir)
	if err != nil {
		t.Fatal(err)
	}
	tab, err := m.CreateTabForTab("")
	if err != nil {
		t.Fatal(err)
	}
	m.RenameTabForTab(tab.ID, "archived tab")
	fa := &fakeArchiver{}
	m.Catalog = fa
	if err := m.CloseTabWithPolicy(tab.ID); err != nil {
		t.Fatal(err)
	}
	if len(fa.upserted) != 1 || fa.upserted[0][0] != tab.ID || fa.upserted[0][2] != "archived tab" {
		t.Fatalf("upserted = %v", fa.upserted)
	}
	if len(fa.folded) != 1 || fa.folded[0] != tab.ID {
		t.Fatalf("folded = %v", fa.folded)
	}
}