package cmd

import (
	"fmt"

	"github.com/PatrickZong/DNSEnumerator/internal/subenum"
	"github.com/spf13/cobra"
)

// InitDNSEnumCommand initializes the subenum command for the CLI.
func (c *CLI) InitDNSEnumCommand() {
	subenumCmd := &cobra.Command{
		Use:   "subenum",
		Short: "Brute force DNS subdomain enumeration",
		Long:  `Enumerate subdomains for a target domain using a wordlist or string of words and DNS lookups.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			domain, err := cmd.Flags().GetString("domain")
			if err != nil {
				fmt.Printf("Error getting domain flag: %v\n", err)
				return err
			}

			wordlist, err := cmd.Flags().GetString("wordlist")
			if err != nil {
				fmt.Printf("Error getting wordlist flag: %v\n", err)
				return err
			}

			fmt.Printf("Enumerating subdomains for %s\n", domain)
			fmt.Printf("Using wordlist: %s\n", wordlist)

			// Calls the Run function from the subenum package (enumerator.go)
			results, err := subenum.Run(domain, wordlist)
			if err != nil {
				fmt.Printf("Error enumerating subdomains: %v\n", err)
				return err
			}

			fmt.Printf("Results: %v\n", results)
			return nil
		},
	}

	// second field is the default value
	subenumCmd.Flags().String("domain", "", "The target domain to enumerate")
	subenumCmd.Flags().String("wordlist", "configs/discover/dns/subdomain/wordlist-test.txt", "Path to the subdomain wordlist file")
	_ = subenumCmd.MarkFlagRequired("domain")

	c.RootCmd.AddCommand(subenumCmd)
}
