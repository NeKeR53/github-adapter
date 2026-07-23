// Package provider resolves the Active Provider for a repository and describes
// how a gh-compatible invocation should be served for it.
package provider

import (
	"errors"
	"fmt"

	"github.com/alexandre/githubadapter/internal/config"
)

// Kind classifies how an Active Provider is served.
type Kind int

const (
	// KindGitHubPassthrough delegates transparently to the native gh (ADR-0001).
	KindGitHubPassthrough Kind = iota
	// KindAdapter routes through a Provider Adapter executable (ADR-0003/0005).
	KindAdapter
)

// Source records where the Active Provider selection came from.
type Source int

const (
	// SourceRepository means a Repository Selection resolved the provider.
	SourceRepository Source = iota
	// SourceGlobalDefault means the Global Default resolved the provider.
	SourceGlobalDefault
)

func (s Source) String() string {
	if s == SourceRepository {
		return "repository selection"
	}
	return "global default"
}

// Active is the resolved Active Provider for the current repository.
type Active struct {
	// Name is the provider name (e.g. "github", "gitlab", or a custom name).
	Name string
	// Kind is how the provider is served.
	Kind Kind
	// Executable is the adapter executable name for KindAdapter; empty for
	// GitHub pass-through.
	Executable string
	// Source records whether repository or global scope decided the provider.
	Source Source
}

// ErrUnknownProvider indicates a selection referencing a provider that is
// neither built-in nor a declared Custom Provider.
type ErrUnknownProvider struct {
	Name   string
	Source Source
}

func (e *ErrUnknownProvider) Error() string {
	return fmt.Sprintf("unknown provider %q from %s", e.Name, e.Source)
}

// Resolve determines the Active Provider for the repository containing dir,
// using the Repository Selection when present and otherwise the Global Default
// (see the Active Provider definition in CONTEXT.md).
func Resolve(dir string, cfg *config.Config) (*Active, error) {
	name, source, err := resolveName(dir, cfg)
	if err != nil {
		return nil, err
	}
	return describe(name, source, cfg)
}

func resolveName(dir string, cfg *config.Config) (string, Source, error) {
	sel, err := config.ReadSelection(dir)
	switch {
	case err == nil:
		return sel, SourceRepository, nil
	case errors.Is(err, config.ErrNoSelection), errors.Is(err, config.ErrNotARepo):
		// Fall back to the Global Default. Routing works outside a repository so
		// that commands like `gh auth status` still reach the right provider.
		return cfg.EffectiveDefault(), SourceGlobalDefault, nil
	default:
		return "", 0, err
	}
}

func describe(name string, source Source, cfg *config.Config) (*Active, error) {
	switch name {
	case config.BuiltinGitHub:
		return &Active{Name: name, Kind: KindGitHubPassthrough, Source: source}, nil
	case config.BuiltinGitLab:
		return &Active{
			Name:       name,
			Kind:       KindAdapter,
			Executable: config.GitLabAdapterExecutable,
			Source:     source,
		}, nil
	default:
		def, ok := cfg.Providers[name]
		if !ok {
			return nil, &ErrUnknownProvider{Name: name, Source: source}
		}
		return &Active{
			Name:       name,
			Kind:       KindAdapter,
			Executable: def.Executable,
			Source:     source,
		}, nil
	}
}
