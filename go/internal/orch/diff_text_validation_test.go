package orch

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/Agent-Field/pr-af/go/internal/config"
	"github.com/Agent-Field/pr-af/go/internal/reasoners"
	"github.com/Agent-Field/pr-af/go/internal/schemas"
)

func TestRunIntakeRejectsMalformedDiffText(t *testing.T) {
	tests := []struct {
		name        string
		diffText    string
		wantContain string
	}{
		{
			name:        "whitespace_only",
			diffText:    "   \n\t\n",
			wantContain: "empty",
		},
		{
			name: "missing_diff_git_header",
			diffText: "--- a/foo.go\n" +
				"+++ b/foo.go\n" +
				"@@ -1,2 +1,2 @@\n" +
				" package foo\n" +
				"-var x = 1\n" +
				"+var x = 2\n",
			wantContain: "diff --git",
		},
		{
			name: "malformed_hunk_header",
			diffText: "diff --git a/foo.go b/foo.go\n" +
				"--- a/foo.go\n" +
				"+++ b/foo.go\n" +
				"@@ not-a-valid-hunk @@\n" +
				"-old\n" +
				"+new\n",
			wantContain: "@@ not-a-valid-hunk @@",
		},
		{
			name: "hunk_line_count_mismatch",
			diffText: "diff --git a/foo.go b/foo.go\n" +
				"--- a/foo.go\n" +
				"+++ b/foo.go\n" +
				"@@ -10,12 +10,12 @@\n" +
				" line1\n" +
				" line2\n" +
				" line3\n" +
				" line4\n" +
				"-old5\n" +
				"+new5\n" +
				" line6\n" +
				" line7\n" +
				" line8\n" +
				" line9\n" +
				" line10\n",
			wantContain: "@@ -10,12 +10,12 @@",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cfg := config.DefaultReviewConfig()
			o := New(Deps{}, schemas.ReviewInput{DiffText: strPtr(tc.diffText)}, cfg)
			o.rfns.intake = func(context.Context, reasoners.Deps, reasoners.IntakeInput) (map[string]any, error) {
				t.Fatal("intake reasoner should not be invoked for malformed diff_text")
				return nil, nil
			}

			_, err := o.runIntake(context.Background())
			if err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
			if !errors.Is(err, ErrBadInput) {
				t.Fatalf("expected ErrBadInput, got: %v", err)
			}
			if !strings.Contains(err.Error(), tc.wantContain) {
				t.Fatalf("expected error %q to contain %q", err.Error(), tc.wantContain)
			}
		})
	}
}

func TestRunIntakeAcceptsValidDiffText(t *testing.T) {
	tests := []struct {
		name     string
		diffText string
		wantPath string
	}{
		{
			name: "standard_go_diff",
			diffText: "diff --git a/foo.go b/foo.go\n" +
				"--- a/foo.go\n" +
				"+++ b/foo.go\n" +
				"@@ -1,2 +1,2 @@\n" +
				" package foo\n" +
				"-var x = 1\n" +
				"+var x = 2\n",
			wantPath: "foo.go",
		},
		{
			name: "hunk_lines_starting_with_triple_dash_or_plus",
			diffText: "diff --git a/notes.md b/notes.md\n" +
				"--- a/notes.md\n" +
				"+++ b/notes.md\n" +
				"@@ -1,3 +1,2 @@\n" +
				" title\n" +
				"----\n" +
				"--- x\n" +
				"+++i;\n",
			wantPath: "notes.md",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cfg := config.DefaultReviewConfig()
			o := New(Deps{}, schemas.ReviewInput{DiffText: strPtr(tc.diffText)}, cfg)
			called := false
			o.rfns.intake = func(context.Context, reasoners.Deps, reasoners.IntakeInput) (map[string]any, error) {
				called = true
				return map[string]any{}, nil
			}

			_, err := o.runIntake(context.Background())
			if err != nil {
				t.Fatalf("expected valid diff_text to succeed, got: %v", err)
			}
			if !called {
				t.Fatal("expected intake reasoner to be invoked for valid diff_text")
			}
			if o.prData == nil || len(o.prData.ChangedFiles) != 1 || o.prData.ChangedFiles[0].Path != tc.wantPath {
				t.Fatalf("unexpected prData: %+v", o.prData)
			}
		})
	}
}
