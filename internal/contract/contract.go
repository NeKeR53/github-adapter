// Package contract exposes the pinned Compatibility Contract metadata. Each ga
// release targets exactly one GitHub CLI version (ADR-0004) derived from the
// real gh binary (ADR-0017).
package contract

const (
	// GAVersion is the ga release version.
	GAVersion = "1.0.0"

	// PinnedGhVersion is the single GitHub CLI version this release reproduces
	// (ADR-0004/0017).
	PinnedGhVersion = "2.92.0"
)
