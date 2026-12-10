// Package cli wires the service commands.
package cli

import (
	"github.com/spf13/cobra"
)

// NewRootCommand builds the root command tree.
func NewRootCommand(version string) *cobra.Command {
	root := &cobra.Command{
		Use:           "base-go-project",
		Short:         "Base Go backend service",
		Version:       version,
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.AddCommand(newServeCmd(version))
	return root
}

// Execute runs the CLI and returns the command error; main maps it to the
// process exit code.
func Execute(version string) error {
	return NewRootCommand(version).Execute()
}
