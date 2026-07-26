package gitlab

import (
	"reflect"
	"testing"
)

func TestTranslatePRCreate(t *testing.T) {
	plan, err := Translate([]string{"pr", "create", "--base", "main", "--head", "feature", "--body", "hi"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"mr", "create", "--target-branch", "main", "--source-branch", "feature", "--description", "hi"}
	if !reflect.DeepEqual(plan.GlabArgs, want) {
		t.Fatalf("glab args = %v, want %v", plan.GlabArgs, want)
	}
}

func TestTranslatePRReady(t *testing.T) {
	plan, err := Translate([]string{"pr", "ready", "123"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"mr", "update", "--ready", "123"}
	if !reflect.DeepEqual(plan.GlabArgs, want) {
		t.Fatalf("glab args = %v, want %v", plan.GlabArgs, want)
	}
}

func TestTranslateRunMapsToCI(t *testing.T) {
	plan, err := Translate([]string{"run", "list"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"ci", "list"}
	if !reflect.DeepEqual(plan.GlabArgs, want) {
		t.Fatalf("glab args = %v, want %v", plan.GlabArgs, want)
	}
}

func TestTranslateLabelList(t *testing.T) {
	plan, err := Translate([]string{"label", "list"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"label", "list"}
	if !reflect.DeepEqual(plan.GlabArgs, want) {
		t.Fatalf("glab args = %v, want %v", plan.GlabArgs, want)
	}
}

func TestTranslateVariableList(t *testing.T) {
	plan, err := Translate([]string{"variable", "list"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"variable", "list"}
	if !reflect.DeepEqual(plan.GlabArgs, want) {
		t.Fatalf("glab args = %v, want %v", plan.GlabArgs, want)
	}
}

func TestWorkflowIsNotAdvertisedWithoutEquivalentSemantics(t *testing.T) {
	entry, ok := Classify("workflow list")
	if !ok {
		t.Fatal("workflow list is not classified")
	}
	if entry.Support != Unsupported {
		t.Fatalf("workflow list support = %s, want unsupported", entry.Support)
	}
	if _, err := Translate([]string{"workflow", "list"}); err == nil {
		t.Fatal("workflow list should return Unsupported Capability")
	}
}

func TestTranslateIssueCommentUsesGlabNote(t *testing.T) {
	plan, err := Translate([]string{"issue", "comment", "42", "--body", "fixed"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"issue", "note", "42", "--message", "fixed"}
	if !reflect.DeepEqual(plan.GlabArgs, want) {
		t.Fatalf("glab args = %v, want %v", plan.GlabArgs, want)
	}
}

func TestTranslatePRReviewApprove(t *testing.T) {
	plan, err := Translate([]string{"pr", "review", "42", "--approve"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"mr", "approve", "42"}
	if !reflect.DeepEqual(plan.GlabArgs, want) {
		t.Fatalf("glab args = %v, want %v", plan.GlabArgs, want)
	}
}

func TestTranslatePRReviewComment(t *testing.T) {
	plan, err := Translate([]string{"pr", "review", "42", "--comment", "--body", "looks good"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"mr", "note", "42", "--message", "looks good"}
	if !reflect.DeepEqual(plan.GlabArgs, want) {
		t.Fatalf("glab args = %v, want %v", plan.GlabArgs, want)
	}
}

func TestTranslatePRReviewRequestChangesIsUnsupported(t *testing.T) {
	_, err := Translate([]string{"pr", "review", "42", "--request-changes", "--body", "please fix"})
	if _, ok := err.(*UnsupportedError); !ok {
		t.Fatalf("expected UnsupportedError, got %T (%v)", err, err)
	}
}

func TestTranslateCheckoutAliasKeepsTargetPositional(t *testing.T) {
	plan, err := Translate([]string{"co", "42"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"mr", "checkout", "42"}
	if !reflect.DeepEqual(plan.GlabArgs, want) {
		t.Fatalf("glab args = %v, want %v", plan.GlabArgs, want)
	}
}

func TestTranslatePRShortFlags(t *testing.T) {
	plan, err := Translate([]string{"pr", "create", "-B", "main", "-H", "feature", "-b", "details"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"mr", "create", "--target-branch", "main", "--source-branch", "feature", "--description", "details"}
	if !reflect.DeepEqual(plan.GlabArgs, want) {
		t.Fatalf("glab args = %v, want %v", plan.GlabArgs, want)
	}
}

func TestTranslateUnsupported(t *testing.T) {
	_, err := Translate([]string{"gist", "create"})
	unsup, ok := err.(*UnsupportedError)
	if !ok {
		t.Fatalf("expected UnsupportedError, got %T (%v)", err, err)
	}
	if unsup.Command != "gist create" {
		t.Fatalf("command = %q", unsup.Command)
	}
}

func TestTranslateUnclassified(t *testing.T) {
	_, err := Translate([]string{"totally-unknown"})
	if _, ok := err.(*UnsupportedError); !ok {
		t.Fatalf("expected UnsupportedError for unclassified command, got %v", err)
	}
}

func TestFlagEqualsForm(t *testing.T) {
	plan, err := Translate([]string{"pr", "create", "--base=main"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"mr", "create", "--target-branch=main"}
	if !reflect.DeepEqual(plan.GlabArgs, want) {
		t.Fatalf("glab args = %v, want %v", plan.GlabArgs, want)
	}
}

func TestScrubGitHubTokens(t *testing.T) {
	in := []string{
		"PATH=/bin",
		"GH_TOKEN=secret",
		"GITHUB_TOKEN=secret2",
		"GH_ENTERPRISE_TOKEN=secret3",
		"GITHUB_ENTERPRISE_TOKEN=secret4",
		"GITLAB_TOKEN=keep",
	}
	got := scrubGitHubTokens(in)
	for _, kv := range got {
		if hasKey(kv, "GH_TOKEN") || hasKey(kv, "GITHUB_TOKEN") ||
			hasKey(kv, "GH_ENTERPRISE_TOKEN") || hasKey(kv, "GITHUB_ENTERPRISE_TOKEN") {
			t.Fatalf("github token leaked: %q", kv)
		}
	}
	found := false
	for _, kv := range got {
		if kv == "GITLAB_TOKEN=keep" {
			found = true
		}
	}
	if !found {
		t.Fatal("GITLAB_TOKEN should be preserved")
	}
}

// TestMatrixExhaustiveNoteForPartialAndUnsupported enforces that Partial and
// Unsupported entries document their boundary/reason (ADR-0002).
func TestMatrixEntriesDocumented(t *testing.T) {
	for _, e := range Matrix() {
		if (e.Support == Partial || e.Support == Unsupported) && e.Note == "" {
			t.Errorf("entry %q is %s but has no note", e.Command, e.Support)
		}
	}
}
