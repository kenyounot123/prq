package tui

import (
	"testing"

	"github.com/kenyounot123/prq/internal/app"
)

func TestReviewInspectorValue(t *testing.T) {
	tests := map[app.ReviewState]string{
		app.ReviewApproved:         "✓ approved",
		app.ReviewChangesRequested: "changes requested",
		app.ReviewRequired:         "○ required",
		app.ReviewNone:             "no review needed",
		app.ReviewUnknown:          "unknown",
	}
	for state, want := range tests {
		if got, _ := reviewInspectorValue(app.PullRequest{Review: state}); got != want {
			t.Errorf("reviewInspectorValue(%q) = %q, want %q", state, got, want)
		}
	}
}

func TestChecksInspectorValue(t *testing.T) {
	tests := []struct {
		name string
		pr   app.PullRequest
		want string
	}{
		{"passing", app.PullRequest{Checks: app.ChecksPassing}, "✓ passing"},
		{"pending", app.PullRequest{Checks: app.ChecksPending}, "◌ pending"},
		{"unknown", app.PullRequest{Checks: app.ChecksUnknown}, "unknown"},
		{"none", app.PullRequest{Checks: app.ChecksNone}, "none"},
		{"one failing", app.PullRequest{Checks: app.ChecksFailing, FailingChecks: []string{"lint / PR Title"}, ChecksTotal: 22}, "1 of 22 failing"},
		{"many failing", app.PullRequest{Checks: app.ChecksFailing, FailingChecks: []string{"lint / PR Title", "deploy"}, ChecksTotal: 22}, "2 of 22 failing"},
		{"failing without names", app.PullRequest{Checks: app.ChecksFailing}, "failing"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, got, _ := checksInspectorValue(tt.pr); got != tt.want {
				t.Fatalf("checksInspectorValue() = %q, want %q", got, tt.want)
			}
		})
	}
}
