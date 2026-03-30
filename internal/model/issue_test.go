package model

import "testing"

func TestIssueStatus_CanTransitionTo(t *testing.T) {
	tests := []struct {
		from   IssueStatus
		to     IssueStatus
		expect bool
	}{
		{IssueStatusBacklog, IssueStatusTodo, true},
		{IssueStatusTodo, IssueStatusInProgress, true},
		{IssueStatusInProgress, IssueStatusDone, true},
		{IssueStatusInProgress, IssueStatusTodo, true},
		{IssueStatusDone, IssueStatusTodo, true},
		{IssueStatusCanceled, IssueStatusBacklog, true},
		{IssueStatusBacklog, IssueStatusCanceled, true},
		{IssueStatusTodo, IssueStatusCanceled, true},
		{IssueStatusInProgress, IssueStatusCanceled, true},
		// 非法流转
		{IssueStatusBacklog, IssueStatusDone, false},
		{IssueStatusBacklog, IssueStatusInProgress, false},
		{IssueStatusTodo, IssueStatusDone, false},
		{IssueStatusDone, IssueStatusInProgress, false},
		{IssueStatusCanceled, IssueStatusTodo, false},
		{IssueStatusCanceled, IssueStatusDone, false},
	}

	for _, tt := range tests {
		t.Run(string(tt.from)+"->"+string(tt.to), func(t *testing.T) {
			got := tt.from.CanTransitionTo(tt.to)
			if got != tt.expect {
				t.Errorf("CanTransitionTo(%s, %s) = %v, want %v", tt.from, tt.to, got, tt.expect)
			}
		})
	}
}

func TestParseIssueStatus(t *testing.T) {
	tests := []struct {
		input   string
		want    IssueStatus
		wantErr bool
	}{
		{"backlog", IssueStatusBacklog, false},
		{"todo", IssueStatusTodo, false},
		{"in_progress", IssueStatusInProgress, false},
		{"done", IssueStatusDone, false},
		{"canceled", IssueStatusCanceled, false},
		{"invalid", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := ParseIssueStatus(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseIssueStatus(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("ParseIssueStatus(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestParsePriority(t *testing.T) {
	tests := []struct {
		input   string
		want    Priority
		wantErr bool
	}{
		{"none", PriorityNone, false},
		{"urgent", PriorityUrgent, false},
		{"high", PriorityHigh, false},
		{"normal", PriorityNormal, false},
		{"low", PriorityLow, false},
		{"1", PriorityUrgent, false},
		{"xyz", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := ParsePriority(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParsePriority(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("ParsePriority(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestIssue_ShortID(t *testing.T) {
	issue := &Issue{SeqNum: 42}
	if got := issue.ShortID(); got != "TF-42" {
		t.Errorf("ShortID() = %q, want %q", got, "TF-42")
	}
}
