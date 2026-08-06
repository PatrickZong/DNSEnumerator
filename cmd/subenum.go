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
			// Get the flags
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

			wordlistFile, err := cmd.Flags().GetString("wordlistFile")
			if err != nil {
				fmt.Printf("Error getting wordlistFile flag: %v\n", err)
				return err
			}

			resolverListFile, err := cmd.Flags().GetString("resolverListFile")
			if err != nil {
				fmt.Printf("Error getting resolverListFile flag: %v\n", err)
				return err
			}

			depth, err := cmd.Flags().GetInt("depth")
			if err != nil {
				fmt.Printf("Error getting depth flag: %v\n", err)
				return err
			}

			threads, err := cmd.Flags().GetInt("threads")
			if err != nil {
				fmt.Printf("Error getting threads flag: %v\n", err)
				return err
			}

			outputFile, err := cmd.Flags().GetString("outputFile")
			if err != nil {
				fmt.Printf("Error getting outputFile flag: %v\n", err)
				return err
			}

			// Check if the wordlist or wordlistFile is provided
			if wordlist == "" && wordlistFile == "" {
				return fmt.Errorf("either wordlist or wordlistFile must be provided")
			}

			// If both are provided, print a notice:
			if wordlist != "" && wordlistFile != "" {
				fmt.Println("Both wordlist and wordlistFile flags are provided.")
			}

			// Build the options struct
			opts := subenum.Options{
				Domain:           domain,
				Wordlist:         wordlist,
				WordlistFile:     wordlistFile,
				ResolverListFile: resolverListFile,
				Depth:            depth,
				Threads:          threads,
				OutputFile:       outputFile,
			}

			fmt.Printf("Enumerating subdomains for %s\n", domain)

			// Calls the Run function from the subenum package (enumerator.go)
			results, stats, err := subenum.Run(opts)
			if err != nil {
				fmt.Printf("Error enumerating subdomains: %v\n", err)
				return err
			}

			subenum.PrintResults(results)
			subenum.PrintStats(stats)

			// Write JSON file if outputFile is provided
			if outputFile != "" {
				if err := subenum.WriteJSONFile(results, outputFile); err != nil {
					fmt.Printf("Error writing JSON output: %v\n", err)
					return err
				}
			}

			return nil
		},
	}

	// Add flags for the subenum command
	// 	second field is the default value
	subenumCmd.Flags().String("domain", "", "The target domain to enumerate")
	subenumCmd.Flags().String("wordlist", "", "The wordlist to use for the enumeration")
	subenumCmd.Flags().String("wordlistFile", "configs/discover/dns/subdomain/wordlist-test.txt", "Path to the subdomain wordlist file")
	subenumCmd.Flags().String("resolverListFile", "", "Path to the resolver list file (if no file is provided, resolver defaults to 8.8.8.8:53 - Google)")
	subenumCmd.Flags().Int("depth", 1, "How many subdomain levels to recurse (1 = wordlist under root only; 2+ = also brute-force under each hit)")
	subenumCmd.Flags().Int("threads", 1, "The number of threads to use (default is 1 - no concurrency)")
	// Empty default via NoOptDefVal
	subenumCmd.Flags().String("outputFile", "", "Write JSON results to a file (default path if flag is set with no value is results.json)")
	subenumCmd.Flags().Lookup("outputFile").NoOptDefVal = "results.json"

	_ = subenumCmd.MarkFlagRequired("domain")

	c.RootCmd.AddCommand(subenumCmd)
}
