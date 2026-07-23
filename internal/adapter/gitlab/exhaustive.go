package gitlab

import (
	_ "embed"
	"encoding/json"
	"sort"
)

// embeddedContract is the pinned gh command surface, compiled into the adapter
// so it can produce an exhaustive per-command matrix at runtime without reading
// files (ADR-0002/0006).
//
//go:embed contract/gh-contract.json
var embeddedContract []byte

type contractCommand struct {
	Path    string `json:"path"`
	IsGroup bool   `json:"isGroup"`
}

type contractDoc struct {
	GhVersion string            `json:"ghVersion"`
	Commands  []contractCommand `json:"commands"`
}

// ContractLeafCommands returns every leaf (non-group) gh command path from the
// embedded pinned contract, sorted.
func ContractLeafCommands() []string {
	var doc contractDoc
	if err := json.Unmarshal(embeddedContract, &doc); err != nil {
		return nil
	}
	var leaves []string
	for _, c := range doc.Commands {
		if !c.IsGroup {
			leaves = append(leaves, c.Path)
		}
	}
	sort.Strings(leaves)
	return leaves
}

// ContractGhVersion returns the pinned gh version the embedded contract targets.
func ContractGhVersion() string {
	var doc contractDoc
	if err := json.Unmarshal(embeddedContract, &doc); err != nil {
		return ""
	}
	return doc.GhVersion
}

// Matrix returns the exhaustive compatibility matrix: every leaf command in the
// pinned contract, each classified as Supported, Partial, or Unsupported. This
// is the ADR-0002 guarantee that no command-surface entry is left unclassified.
func Matrix() []Entry {
	leaves := ContractLeafCommands()
	entries := make([]Entry, 0, len(leaves))
	for _, path := range leaves {
		e, ok := Classify(path)
		if !ok {
			// Unknown family: surface it as Unsupported with an explicit reason
			// rather than dropping it, so the matrix stays exhaustive.
			e = Entry{Command: path, Support: Unsupported, Note: "unclassified command family"}
		}
		e.Command = path
		entries = append(entries, e)
	}
	return entries
}
