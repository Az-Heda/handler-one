// Package cmd builds the root command. Each application adds one subcommand.
package cmd

import (
	"github.com/spf13/cobra"

	"handler-one/apps/gitlane"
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
	root.AddCommand(gitlane.NewCommand())
	return root
}
