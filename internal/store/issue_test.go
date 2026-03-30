package store

import (
	"testing"

	"github.com/infinityflow/taskflow/internal/model"
)

func createTestProject(t *testing.T, s *Store) *model.Project {
	t.Helper()
	ps := NewProjectStore(s)
	p, err := ps.Create("TestProject", "")
	if err != nil {
		t.Fatalf("create test project: %v", err)
	}
	return p
}

func TestIssueStore_Create(t *testing.T) {
	s := newTestStore(t)
	p := createTestProject(t, s)
	is := NewIssueStore(s)

	issue, err := is.Create(&IssueCreateParams{
		ProjectID: p.ID,
		Title:     "Fix login bug",
		Priority:  model.PriorityHigh,
	})
	if err != nil {
		t.Fatalf("Create() error: %v", err)
	}
	if issue.SeqNum != 1 {
		t.Errorf("SeqNum = %d, want 1", issue.SeqNum)
	}
	if issue.ShortID() != "TF-1" {
		t.Errorf("ShortID() = %q, want TF-1", issue.ShortID())
	}
	if issue.Status != model.IssueStatusBacklog {
		t.Errorf("Status = %q, want backlog", issue.Status)
	}
}

func TestIssueStore_Create_SubIssue(t *testing.T) {
	s := newTestStore(t)
	p := createTestProject(t, s)
	is := NewIssueStore(s)

	parent, _ := is.Create(&IssueCreateParams{ProjectID: p.ID, Title: "Epic"})
	child, err := is.Create(&IssueCreateParams{
		ProjectID: p.ID,
		Title:     "Sub task",
		ParentID:  &parent.ID,
	})
	if err != nil {
		t.Fatalf("Create sub-issue error: %v", err)
	}
	if child.ParentID == nil || *child.ParentID != parent.ID {
		t.Error("ParentID not set correctly")
	}
}

func TestIssueStore_GetByShortID(t *testing.T) {
	s := newTestStore(t)
	p := createTestProject(t, s)
	is := NewIssueStore(s)

	is.Create(&IssueCreateParams{ProjectID: p.ID, Title: "Test"})
	got, err := is.GetByShortID("TF-1")
	if err != nil {
		t.Fatalf("GetByShortID() error: %v", err)
	}
	if got.Title != "Test" {
		t.Errorf("Title = %q, want Test", got.Title)
	}
}

func TestIssueStore_List_FilterByStatus(t *testing.T) {
	s := newTestStore(t)
	p := createTestProject(t, s)
	is := NewIssueStore(s)

	is.Create(&IssueCreateParams{ProjectID: p.ID, Title: "A"})
	issue2, _ := is.Create(&IssueCreateParams{ProjectID: p.ID, Title: "B"})
	is.Move(issue2.ID, model.IssueStatusTodo)

	list, err := is.List(&IssueListParams{ProjectID: p.ID, Status: "todo"})
	if err != nil {
		t.Fatalf("List() error: %v", err)
	}
	if len(list) != 1 {
		t.Errorf("len = %d, want 1", len(list))
	}
}

func TestIssueStore_Move_ValidTransition(t *testing.T) {
	s := newTestStore(t)
	p := createTestProject(t, s)
	is := NewIssueStore(s)

	issue, _ := is.Create(&IssueCreateParams{ProjectID: p.ID, Title: "Test"})
	updated, err := is.Move(issue.ID, model.IssueStatusTodo)
	if err != nil {
		t.Fatalf("Move() error: %v", err)
	}
	if updated.Status != model.IssueStatusTodo {
		t.Errorf("Status = %q, want todo", updated.Status)
	}
}

func TestIssueStore_Move_InvalidTransition(t *testing.T) {
	s := newTestStore(t)
	p := createTestProject(t, s)
	is := NewIssueStore(s)

	issue, _ := is.Create(&IssueCreateParams{ProjectID: p.ID, Title: "Test"})
	_, err := is.Move(issue.ID, model.IssueStatusDone)
	if err == nil {
		t.Error("expected error for invalid transition backlog -> done")
	}
}

func TestIssueStore_Delete(t *testing.T) {
	s := newTestStore(t)
	p := createTestProject(t, s)
	is := NewIssueStore(s)

	issue, _ := is.Create(&IssueCreateParams{ProjectID: p.ID, Title: "Test"})
	err := is.Delete(issue.ID)
	if err != nil {
		t.Fatalf("Delete() error: %v", err)
	}

	_, err = is.GetByID(issue.ID)
	if err == nil {
		t.Error("expected error after delete")
	}
}
