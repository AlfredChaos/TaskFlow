package store

import (
	"testing"

	"github.com/infinityflow/taskflow/internal/model"
)

func TestProjectStore_Create(t *testing.T) {
	s := newTestStore(t)
	ps := NewProjectStore(s)

	p, err := ps.Create("Sprint 1", "First sprint")
	if err != nil {
		t.Fatalf("Create() error: %v", err)
	}
	if p.Name != "Sprint 1" {
		t.Errorf("Name = %q, want %q", p.Name, "Sprint 1")
	}
	if p.Status != model.ProjectStatusActive {
		t.Errorf("Status = %q, want %q", p.Status, model.ProjectStatusActive)
	}
	if p.ID == "" {
		t.Error("ID should not be empty")
	}
}

func TestProjectStore_Create_DuplicateName(t *testing.T) {
	s := newTestStore(t)
	ps := NewProjectStore(s)

	_, err := ps.Create("Sprint 1", "")
	if err != nil {
		t.Fatalf("Create() error: %v", err)
	}

	_, err = ps.Create("Sprint 1", "")
	if err == nil {
		t.Error("expected error for duplicate name")
	}
}

func TestProjectStore_GetByID(t *testing.T) {
	s := newTestStore(t)
	ps := NewProjectStore(s)

	created, _ := ps.Create("Test", "")
	got, err := ps.GetByID(created.ID)
	if err != nil {
		t.Fatalf("GetByID() error: %v", err)
	}
	if got.Name != "Test" {
		t.Errorf("Name = %q, want %q", got.Name, "Test")
	}
}

func TestProjectStore_GetByName(t *testing.T) {
	s := newTestStore(t)
	ps := NewProjectStore(s)

	ps.Create("Alpha", "")
	got, err := ps.GetByName("Alpha")
	if err != nil {
		t.Fatalf("GetByName() error: %v", err)
	}
	if got.Name != "Alpha" {
		t.Errorf("Name = %q, want %q", got.Name, "Alpha")
	}
}

func TestProjectStore_List(t *testing.T) {
	s := newTestStore(t)
	ps := NewProjectStore(s)

	ps.Create("A", "")
	ps.Create("B", "")

	list, err := ps.List("")
	if err != nil {
		t.Fatalf("List() error: %v", err)
	}
	if len(list) != 2 {
		t.Errorf("len = %d, want 2", len(list))
	}
}

func TestProjectStore_List_FilterStatus(t *testing.T) {
	s := newTestStore(t)
	ps := NewProjectStore(s)

	p, _ := ps.Create("A", "")
	ps.Create("B", "")
	ps.Update(p.ID, &ProjectUpdateParams{Status: strPtr("archived")})

	list, err := ps.List("active")
	if err != nil {
		t.Fatalf("List(active) error: %v", err)
	}
	if len(list) != 1 {
		t.Errorf("len = %d, want 1", len(list))
	}
}

func TestProjectStore_Update(t *testing.T) {
	s := newTestStore(t)
	ps := NewProjectStore(s)

	p, _ := ps.Create("Old", "")
	updated, err := ps.Update(p.ID, &ProjectUpdateParams{Name: strPtr("New")})
	if err != nil {
		t.Fatalf("Update() error: %v", err)
	}
	if updated.Name != "New" {
		t.Errorf("Name = %q, want %q", updated.Name, "New")
	}
}

func TestProjectStore_Delete(t *testing.T) {
	s := newTestStore(t)
	ps := NewProjectStore(s)

	p, _ := ps.Create("ToDelete", "")
	err := ps.Delete(p.ID)
	if err != nil {
		t.Fatalf("Delete() error: %v", err)
	}

	_, err = ps.GetByID(p.ID)
	if err == nil {
		t.Error("expected error after delete")
	}
}

func strPtr(s string) *string { return &s }
