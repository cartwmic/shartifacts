package store

import (
	"os"
	"path/filepath"
	"testing"
)

// A data directory written before sources existed opens, and its pages list with no source.
func TestSourceMigration(t *testing.T) {
	dir := t.TempDir()
	old := `{"id":"0123456789ab","created_at":"2026-01-02T03:04:05Z","tags":["old"],"revisions":[{"version":1,"title":"Old page","kind":"markdown","content":"# Old","created_at":"2026-01-02T03:04:05Z"}]}`
	if e := os.WriteFile(filepath.Join(dir, "0123456789ab.json"), []byte(old), 0600); e != nil {
		t.Fatal(e)
	}
	s, e := Open(dir)
	if e != nil {
		t.Fatal(e)
	}
	list := s.List(IncludeArchived)
	if len(list) != 1 || list[0].Title != "Old page" || list[0].Source != nil {
		t.Fatalf("%+v", list)
	}
	// Changing it keeps source null and loses nothing.
	a, e := s.Save("0123456789ab", Input{Content: "# New", BaseVersion: 1, Source: &Source{Origin: "x", Thread: "y"}})
	if e != nil || a.Source != nil || len(a.Revisions) != 2 || a.Tags[0] != "old" {
		t.Fatal(e, a)
	}
	again, e := Open(dir)
	if e != nil {
		t.Fatal(e)
	}
	if l := again.List(IncludeArchived); len(l) != 1 || l[0].Version != 2 || l[0].Source != nil {
		t.Fatalf("%+v", l)
	}
}

func TestWriterReceipts(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	page := func(src *Source) string {
		a, err := s.Save("", Input{Title: "Title", Kind: "markdown", Content: "Text", Source: src})
		if err != nil {
			t.Fatal(err)
		}
		return a.ID
	}
	known, missing, conflict, old := page(&Source{"personal", "original"}), page(nil), page(nil), page(nil)
	placeholder := page(&Source{"work", "none"})
	partial, same := page(&Source{"", "none"}), page(&Source{"personal", "none"})
	path := filepath.Join(dir, "writer-receipts.jsonl")
	lines := ""
	for _, id := range []string{known, conflict, old, old, placeholder, partial, same} {
		lines += `{"id":"` + id + `","origin":"personal","thread":"first"}` + "\n"
	}
	lines += `{"id":"` + conflict + `","origin":"personal","thread":"other"}` + "\n"
	if err := os.WriteFile(path, []byte(lines), 0600); err != nil {
		t.Fatal(err)
	}
	s, err = Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range s.List(IncludeArchived) {
		a, err := s.Get(item.ID)
		if err != nil {
			t.Fatal(err)
		}
		for _, src := range []*Source{a.Source, item.Source} {
			switch item.ID {
			case old, partial, same:
				if src == nil || *src != (Source{"personal", "first"}) {
					t.Fatal("lost receipt", src)
				}
			case known:
				if src == nil || src.Thread != "original" {
					t.Fatal("overrode original", src)
				}
			case placeholder:
				if src == nil || *src != (Source{"work", ""}) {
					t.Fatal("changed origin", src)
				}
			case missing, conflict:
				if src != nil {
					t.Fatal("guessed writer", src)
				}
			}
		}
	}
	a, err := s.Save(old, Input{Content: "edit", BaseVersion: 1})
	if err != nil || a.Source == nil || a.Source.Thread != "first" {
		t.Fatal(err, a.Source)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	s, err = Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	a, err = s.Get(old)
	if err != nil || a.Source != nil || len(a.Revisions) != 2 {
		t.Fatal("receipt rollback changed history", err, a.Source)
	}
}
