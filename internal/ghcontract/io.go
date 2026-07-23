package ghcontract

import (
	"encoding/json"
	"fmt"
	"os"
)

// WriteFile writes the contract as stable, indented JSON.
func WriteFile(c *Contract, path string) error {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("encode contract: %w", err)
	}
	data = append(data, '\n')
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("write contract: %w", err)
	}
	return nil
}

// Load reads a contract manifest from disk.
func Load(path string) (*Contract, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var c Contract
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("parse contract %s: %w", path, err)
	}
	return &c, nil
}

// Find returns the command with the given path, if present.
func (c *Contract) Find(path string) (*Command, bool) {
	for i := range c.Commands {
		if c.Commands[i].Path == path {
			return &c.Commands[i], true
		}
	}
	return nil, false
}
