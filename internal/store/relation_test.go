package store

import (
	"testing"

	"github.com/infinityflow/taskflow/internal/model"
)

func TestRelationStore_AddAndList(t *testing.T) {
	s := newTestStore(t)
	p := createTestProject(t, s)
	is := NewIssueStore(s)
	rs := NewRelationStore(s)

	i1, _ := is.Create(&IssueCreateParams{ProjectID: p.ID, Title: "A"})
	i2, _ := is.Create(&IssueCreateParams{ProjectID: p.ID, Title: "B"})

	rel, err := rs.Add(i1.ID, i2.ID, model.RelationBlocks)
	if err != nil {
		t.Fatalf("Add() error: %v", err)
	}
	if rel.Type != model.RelationBlocks {
		t.Errorf("Type = %q, want blocks", rel.Type)
	}

	list, err := rs.List(i1.ID)
	if err != nil {
		t.Fatalf("List() error: %v", err)
	}
	if len(list) != 1 {
		t.Errorf("len = %d, want 1", len(list))
	}
}

func TestRelationStore_Remove(t *testing.T) {
	s := newTestStore(t)
	p := createTestProject(t, s)
	is := NewIssueStore(s)
	rs := NewRelationStore(s)

	i1, _ := is.Create(&IssueCreateParams{ProjectID: p.ID, Title: "A"})
	i2, _ := is.Create(&IssueCreateParams{ProjectID: p.ID, Title: "B"})

	rel, _ := rs.Add(i1.ID, i2.ID, model.RelationBlocks)
	err := rs.Remove(rel.ID)
	if err != nil {
		t.Fatalf("Remove() error: %v", err)
	}

	list, _ := rs.List(i1.ID)
	if len(list) != 0 {
		t.Errorf("len = %d, want 0", len(list))
	}
}
