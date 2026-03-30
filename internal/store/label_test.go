package store

import "testing"

func TestLabelStore_CreateAndList(t *testing.T) {
	s := newTestStore(t)
	ls := NewLabelStore(s)

	l, err := ls.Create("bug", "#ff0000")
	if err != nil {
		t.Fatalf("Create() error: %v", err)
	}
	if l.Name != "bug" {
		t.Errorf("Name = %q, want bug", l.Name)
	}

	list, err := ls.List()
	if err != nil {
		t.Fatalf("List() error: %v", err)
	}
	if len(list) != 1 {
		t.Errorf("len = %d, want 1", len(list))
	}
}

func TestLabelStore_AddToIssue(t *testing.T) {
	s := newTestStore(t)
	p := createTestProject(t, s)
	is := NewIssueStore(s)
	ls := NewLabelStore(s)

	issue, _ := is.Create(&IssueCreateParams{ProjectID: p.ID, Title: "Test"})
	label, _ := ls.Create("bug", "#ff0000")

	err := ls.AddToIssue(issue.ID, label.Name)
	if err != nil {
		t.Fatalf("AddToIssue() error: %v", err)
	}

	labels, err := ls.ListForIssue(issue.ID)
	if err != nil {
		t.Fatalf("ListForIssue() error: %v", err)
	}
	if len(labels) != 1 {
		t.Errorf("len = %d, want 1", len(labels))
	}
}

func TestLabelStore_RemoveFromIssue(t *testing.T) {
	s := newTestStore(t)
	p := createTestProject(t, s)
	is := NewIssueStore(s)
	ls := NewLabelStore(s)

	issue, _ := is.Create(&IssueCreateParams{ProjectID: p.ID, Title: "Test"})
	ls.Create("bug", "")
	ls.AddToIssue(issue.ID, "bug")

	err := ls.RemoveFromIssue(issue.ID, "bug")
	if err != nil {
		t.Fatalf("RemoveFromIssue() error: %v", err)
	}

	labels, _ := ls.ListForIssue(issue.ID)
	if len(labels) != 0 {
		t.Errorf("len = %d, want 0", len(labels))
	}
}
