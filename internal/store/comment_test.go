package store

import "testing"

func TestCommentStore_AddAndList(t *testing.T) {
	s := newTestStore(t)
	p := createTestProject(t, s)
	is := NewIssueStore(s)
	cs := NewCommentStore(s)

	issue, _ := is.Create(&IssueCreateParams{ProjectID: p.ID, Title: "Test"})

	c, err := cs.Add(issue.ID, "First comment", "alice")
	if err != nil {
		t.Fatalf("Add() error: %v", err)
	}
	if c.Body != "First comment" {
		t.Errorf("Body = %q, want %q", c.Body, "First comment")
	}

	cs.Add(issue.ID, "Second comment", "bob")

	list, err := cs.List(issue.ID)
	if err != nil {
		t.Fatalf("List() error: %v", err)
	}
	if len(list) != 2 {
		t.Errorf("len = %d, want 2", len(list))
	}
}
