package cli

import (
	"errors"
	"fmt"
	"os"
	"sort"

	"github.com/alexandre/githubadapter/internal/config"
	"github.com/alexandre/githubadapter/internal/contract"
	"github.com/alexandre/githubadapter/internal/provider"
)

func cwd() string {
	d, _ := os.Getwd()
	return d
}

// cmdUse sets the Repository Selection in the local .git/config (ADR-0007).
func cmdUse(args []string, s Streams) int {
	if len(args) != 1 {
		fmt.Fprintln(s.Stderr, "usage: ga use <provider>")
		return 2
	}
	name := args[0]
	cfg, err := config.Load()
	if err != nil {
		return fail(s, err)
	}
	if !cfg.Known(name) {
		fmt.Fprintf(s.Stderr, "ga: unknown provider %q; declare it with 'ga custom add' first\n", name)
		return 1
	}
	if err := config.WriteSelection(cwd(), name); err != nil {
		if errors.Is(err, config.ErrNotARepo) {
			fmt.Fprintln(s.Stderr, "ga: not inside a git repository")
			return 1
		}
		return fail(s, err)
	}
	fmt.Fprintf(s.Stdout, "Repository provider set to %q.\n", name)
	return 0
}

// cmdDefault shows or sets the Global Default provider.
func cmdDefault(args []string, s Streams) int {
	cfg, err := config.Load()
	if err != nil {
		return fail(s, err)
	}
	if len(args) == 0 {
		fmt.Fprintf(s.Stdout, "%s\n", cfg.EffectiveDefault())
		return 0
	}
	if len(args) != 1 {
		fmt.Fprintln(s.Stderr, "usage: ga default [provider]")
		return 2
	}
	name := args[0]
	if !cfg.Known(name) {
		fmt.Fprintf(s.Stderr, "ga: unknown provider %q; declare it with 'ga custom add' first\n", name)
		return 1
	}
	cfg.DefaultProvider = name
	if err := cfg.Save(); err != nil {
		return fail(s, err)
	}
	fmt.Fprintf(s.Stdout, "Global default provider set to %q.\n", name)
	return 0
}

// cmdProvider prints the Active Provider and where it was resolved from.
func cmdProvider(args []string, s Streams) int {
	cfg, err := config.Load()
	if err != nil {
		return fail(s, err)
	}
	active, err := provider.Resolve(cwd(), cfg)
	if err != nil {
		return fail(s, err)
	}
	fmt.Fprintf(s.Stdout, "%s (%s)\n", active.Name, active.Source)
	return 0
}

// cmdProviders lists built-in and Custom Providers with availability.
func cmdProviders(args []string, s Streams) int {
	cfg, err := config.Load()
	if err != nil {
		return fail(s, err)
	}
	def := cfg.EffectiveDefault()
	type row struct {
		name, kind, exe string
	}
	rows := []row{
		{config.BuiltinGitHub, "built-in", "gh"},
		{config.BuiltinGitLab, "built-in", config.GitLabAdapterExecutable},
	}
	names := make([]string, 0, len(cfg.Providers))
	for n := range cfg.Providers {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		rows = append(rows, row{n, "custom", cfg.Providers[n].Executable})
	}
	for _, r := range rows {
		marker := "  "
		if r.name == def {
			marker = "* "
		}
		avail := "available"
		if _, err := lookExec(r.exe); err != nil {
			avail = "unavailable"
		}
		fmt.Fprintf(s.Stdout, "%s%-14s %-8s %-12s (%s)\n", marker, r.name, r.kind, avail, r.exe)
	}
	return 0
}

// cmdCustom declares or removes a Custom Provider (ADR-0003).
func cmdCustom(args []string, s Streams) int {
	if len(args) == 0 {
		fmt.Fprintln(s.Stderr, "usage: ga custom <add|remove> ...")
		return 2
	}
	cfg, err := config.Load()
	if err != nil {
		return fail(s, err)
	}
	switch args[0] {
	case "add":
		if len(args) != 3 {
			fmt.Fprintln(s.Stderr, "usage: ga custom add <name> <executable>")
			return 2
		}
		name, exe := args[1], args[2]
		if config.IsBuiltin(name) {
			fmt.Fprintf(s.Stderr, "ga: %q is a built-in provider name\n", name)
			return 1
		}
		cfg.Providers[name] = config.ProviderDef{Executable: exe}
		if err := cfg.Save(); err != nil {
			return fail(s, err)
		}
		fmt.Fprintf(s.Stdout, "Custom provider %q -> %q declared.\n", name, exe)
		return 0
	case "remove":
		if len(args) != 2 {
			fmt.Fprintln(s.Stderr, "usage: ga custom remove <name>")
			return 2
		}
		name := args[1]
		if _, ok := cfg.Providers[name]; !ok {
			fmt.Fprintf(s.Stderr, "ga: no custom provider named %q\n", name)
			return 1
		}
		delete(cfg.Providers, name)
		if cfg.DefaultProvider == name {
			cfg.DefaultProvider = ""
		}
		if err := cfg.Save(); err != nil {
			return fail(s, err)
		}
		fmt.Fprintf(s.Stdout, "Custom provider %q removed.\n", name)
		return 0
	default:
		fmt.Fprintf(s.Stderr, "ga: unknown custom subcommand %q\n", args[0])
		return 2
	}
}

// cmdVersion prints ga and pinned gh contract versions (ADR-0004).
func cmdVersion(args []string, s Streams) int {
	fmt.Fprintf(s.Stdout, "ga %s (gh contract %s)\n", contract.GAVersion, contract.PinnedGhVersion)
	return 0
}

func fail(s Streams, err error) int {
	fmt.Fprintf(s.Stderr, "ga: %v\n", err)
	return 1
}
