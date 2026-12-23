// Package cmd builds the root command. Each application adds one subcommand.
package cmd

import (
	"github.com/spf13/cobra"

	"handler-one/apps/gitlane"
	"handler-one/apps/postcli"
	"handler-one/apps/sshman"
)

// NewRootCommand returns the root command.
func NewRootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:           "handler-one",
		Short:         "A collection of terminal applications",
		Args:          cobra.NoArgs,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(c *cobra.Command, _ []string) error {
			return c.Help()
		},
	}
	// The completion command still works, but the help does not list it.
	root.CompletionOptions.HiddenDefaultCmd = true
	root.AddCommand(gitlane.NewCommand(), postcli.NewCommand(), sshman.NewCommand())
	return root
}
