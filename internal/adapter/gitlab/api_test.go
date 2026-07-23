package gitlab

import (
	"reflect"
	"testing"
)

func TestAPIAllowedEndpoint(t *testing.T) {
	plan, err := Translate([]string{"api", "repos/acme/widgets/pulls"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"api", "projects/acme%2Fwidgets/merge_requests"}
	if !reflect.DeepEqual(plan.GlabArgs, want) {
		t.Fatalf("glab args = %v, want %v", plan.GlabArgs, want)
	}
}

func TestAPIUnknownEndpointUnsupported(t *testing.T) {
	_, err := Translate([]string{"api", "repos/acme/widgets/actions/runs"})
	if _, ok := err.(*UnsupportedError); !ok {
		t.Fatalf("expected UnsupportedError, got %v", err)
	}
}

func TestAPIGraphQLUnsupported(t *testing.T) {
	_, err := Translate([]string{"api", "graphql", "-f", "query=..."})
	if _, ok := err.(*UnsupportedError); !ok {
		t.Fatalf("expected UnsupportedError for graphql, got %v", err)
	}
}

func TestAPIForwardsFlags(t *testing.T) {
	plan, err := Translate([]string{"api", "user", "--jq", ".login"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"api", "user", "--jq", ".login"}
	if !reflect.DeepEqual(plan.GlabArgs, want) {
		t.Fatalf("glab args = %v, want %v", plan.GlabArgs, want)
	}
}

func TestAPIMethodMismatchUnsupported(t *testing.T) {
	// DELETE on an allowlisted GET-only endpoint must not be translated.
	_, err := Translate([]string{"api", "-X", "DELETE", "repos/acme/widgets"})
	if _, ok := err.(*UnsupportedError); !ok {
		t.Fatalf("expected UnsupportedError for method mismatch, got %v", err)
	}
}
