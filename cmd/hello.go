package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// InitHelloCommand initializes the hello command for the CLI.
func (c *CLI) InitHelloCommand() {
	helloCmd := &cobra.Command{
		Use:   "hello",
		Short: "Print a greeting message",
		Long:  `Print a greeting message to the console with the provided name.`,
		Run: func(cmd *cobra.Command, args []string) {
			name, err := cmd.Flags().GetString("name")
			if err != nil {
				fmt.Printf("Error getting name flag: %v\n", err)
				return
			}

			fmt.Printf("Hello, %s!\n", name)
		},
	}

	helloCmd.Flags().String("name", "World", "The name to greet")
	_ = helloCmd.MarkFlagRequired("name")

	c.RootCmd.AddCommand(helloCmd)
}
