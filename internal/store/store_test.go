package store

import (
	"os"
	"path/filepath"
	"testing"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")
	s, err := New(dbPath)
	if err != nil {
		t.Fatalf("New(%q) failed: %v", dbPath, err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func TestNew_CreatesDatabase(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "sub", "test.db")
	s, err := New(dbPath)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}
	defer s.Close()

	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		t.Error("database file not created")
	}
}

func TestNew_MigrationCreatesAllTables(t *testing.T) {
	s := newTestStore(t)

	tables := []string{"project", "issue", "label", "issue_label", "comment", "issue_relation", "seq_counter"}
	for _, table := range tables {
		var name string
		err := s.DB().QueryRow(
			"SELECT name FROM sqlite_master WHERE type='table' AND name=?", table,
		).Scan(&name)
		if err != nil {
			t.Errorf("table %q not found: %v", table, err)
		}
	}
}

func TestNextSeqNum(t *testing.T) {
	s := newTestStore(t)

	seq1, err := s.NextSeqNum()
	if err != nil {
		t.Fatalf("NextSeqNum() error: %v", err)
	}
	if seq1 != 1 {
		t.Errorf("first seq = %d, want 1", seq1)
	}

	seq2, err := s.NextSeqNum()
	if err != nil {
		t.Fatalf("NextSeqNum() error: %v", err)
	}
	if seq2 != 2 {
		t.Errorf("second seq = %d, want 2", seq2)
	}
}
