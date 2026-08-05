// Package cmd implements the CobraCLI commands for the CLI. Subcommands for the CLI should all live within
// this package.
package cmd

import (
	"github.com/spf13/cobra"
)

// CLI is the main struct for the CLI application.
type CLI struct {
	Version    string
	RootCmd    *cobra.Command
	VersionCmd *cobra.Command
}

// NewCLI creates a new CLI struct with the given version.
func NewCLI(version string) *CLI {
	cli := CLI{
		Version: version,
	}
	return &cli
}

// InitRootCommand initializes the root command for the CLI.
func (c *CLI) InitRootCommand() {
	c.RootCmd = &cobra.Command{
		Use:   "dnsenumerator",
		Short: "DNS enumeration and discovery tools",
		Long:  `CLI for DNS subdomain enumeration and related discovery workflows.`,
	}

	c.VersionCmd = &cobra.Command{
		Use:   "version",
		Short: "Prints the version number",
		Run: func(cmd *cobra.Command, args []string) {
			cmd.Println(c.Version)
		},
	}
	c.RootCmd.AddCommand(c.VersionCmd)
}
