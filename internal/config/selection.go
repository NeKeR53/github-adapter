package config

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// selectionKey is the local git config key holding the Repository Selection.
// It lives in .git/config so it stays uncommitted (ADR-0007).
const selectionKey = "ga.provider"

// ErrNoSelection indicates the repository has no Repository Selection.
var ErrNoSelection = errors.New("no repository selection")

// ErrNotARepo indicates the working directory is not inside a git repository.
var ErrNotARepo = errors.New("not a git repository")

// gitRunner runs a git subcommand in dir and returns trimmed stdout. It is a
// package variable so tests can substitute a fake.
var gitRunner = func(dir string, args ...string) (string, int, error) {
	cmd := exec.Command("git", args...)
	if dir != "" {
		cmd.Dir = dir
	}
	var out, errBuf bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errBuf
	err := cmd.Run()
	code := 0
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		code = exitErr.ExitCode()
		err = nil
	}
	return strings.TrimRight(out.String(), "\n"), code, err
}

// ReadSelection returns the Repository Selection for the repository containing
// dir. It returns ErrNoSelection when unset and ErrNotARepo when dir is not in a
// repository.
func ReadSelection(dir string) (string, error) {
	val, code, err := gitRunner(dir, "config", "--local", "--get", selectionKey)
	if err != nil {
		return "", fmt.Errorf("run git config: %w", err)
	}
	switch code {
	case 0:
		if val == "" {
			return "", ErrNoSelection
		}
		return val, nil
	case 1:
		// Key is absent, but the local config may still be readable.
		return "", ErrNoSelection
	default:
		// git config exits 128 outside a repository.
		return "", ErrNotARepo
	}
}

// WriteSelection sets the Repository Selection in the local .git/config.
func WriteSelection(dir, provider string) error {
	_, code, err := gitRunner(dir, "config", "--local", selectionKey, provider)
	if err != nil {
		return fmt.Errorf("run git config: %w", err)
	}
	if code != 0 {
		return ErrNotARepo
	}
	return nil
}

// ClearSelection removes any Repository Selection from the local .git/config.
func ClearSelection(dir string) error {
	_, code, err := gitRunner(dir, "config", "--local", "--unset", selectionKey)
	if err != nil {
		return fmt.Errorf("run git config: %w", err)
	}
	// Exit 5 means the key was already absent, which is fine.
	if code != 0 && code != 5 {
		return ErrNotARepo
	}
	return nil
}
