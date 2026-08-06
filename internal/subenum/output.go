package subenum

import (
	"encoding/json"
	"fmt"
	"os"
)

// PrintResults writes a human-readable summary of answers to stdout.
func PrintResults(results []Answer) {
	fmt.Println("\nResults:")
	fmt.Println("--------")
	if len(results) == 0 {
		fmt.Println("No valid subdomains found")
		return
	}

	for _, result := range results {
		fmt.Println("Domain:", result.Domain)
		for _, record := range result.Records {
			fmt.Println("  - ", record.Type, "|", record.Value)
			if record.Type == "MX" {
				fmt.Println("   -- Priority:", record.Priority)
			}
		}
		fmt.Println("--------------------------------")
	}
}

// PrintStats writes run statistics to stdout.
func PrintStats(stats Stats) {
	fmt.Println("\nStatistics:")
	fmt.Println("-----------")
	fmt.Println("Time taken:", stats.TimeTaken)
	fmt.Println("Threads used:", stats.ThreadsUsed)
	fmt.Println("Words processed:", stats.WordsProcessed)
	fmt.Println("Hits found:", stats.HitsFound)
	fmt.Println("-----------")
}

// WriteJSONFile stores answers as indented JSON for downstream consumers
// (e.g. a knowledge-graph import pipeline).
func WriteJSONFile(results []Answer, filename string) error {
	if filename == "" {
		fmt.Println("No filename provided, defaulting to 'results.json'")
		filename = "results.json"
	}

	jsonData, err := json.MarshalIndent(results, "", "  ")

	if err != nil {
		return fmt.Errorf("marshaling results to JSON: %w", err)
	}

	if err := os.WriteFile(filename, jsonData, 0644); err != nil {
		return fmt.Errorf("writing JSON file %s: %w", filename, err)
	}

	fmt.Println("Results written to", filename)

	return nil
}

// DisplayBadResolvers displays the resolvers that have failed to resolve a domain at least 2 times
func DisplayBadResolvers(badResolvers map[string]int) {
	for resolver, count := range badResolvers {
		if count >= 2 {
			fmt.Printf("NOTICE: Resolver %s has failed %d times\n", resolver, count)
		}
	}
}
