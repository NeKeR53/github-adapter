package gitlab

import (
	"fmt"
	"io"
)

// printMatrix writes the exhaustive compatibility matrix as a stable,
// inspectable table (ADR-0002/0006).
func printMatrix(w io.Writer) {
	fmt.Fprintf(w, "%-26s %-11s %s\n", "COMMAND", "SUPPORT", "NOTE")
	for _, e := range Matrix() {
		fmt.Fprintf(w, "%-26s %-11s %s\n", e.Command, e.Support, e.Note)
	}
}
