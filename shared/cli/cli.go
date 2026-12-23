// Package cli runs the command of one application as its own executable.
package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// Run executes cmd and exits with status 1 on an error.
func Run(cmd *cobra.Command) {
	// The completion command still works, but the help does not list it.
	cmd.CompletionOptions.HiddenDefaultCmd = true
	cmd.SilenceUsage = true
	cmd.SilenceErrors = true
	if err := cmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
