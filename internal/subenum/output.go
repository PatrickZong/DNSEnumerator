package subenum

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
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
		fmt.Printf("Domain: %s (%d)\n", result.Domain, result.Depth)
		fmt.Printf("Parent Domain: %s | Resolver: %s | Timestamp: %s (UTC)\n", result.ParentDomain, result.Resolver, result.Timestamp.Format(time.RFC3339))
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
	fmt.Println("Max Depth:", stats.MaxDepth)
	fmt.Println("Levels Recursed:", stats.LevelsRecursed)
	fmt.Println("Threads used:", stats.ThreadsUsed)
	fmt.Println("Words processed:", stats.WordsProcessed)
	fmt.Println("Candidates processed:", stats.CandidatesProcessed)
	fmt.Println("Hits found:", stats.HitsFound)
	fmt.Println("-----------")
}

// Output is the top-level JSON document written for downstream consumers
// (e.g. a knowledge-graph import pipeline).
type Output struct {
	Domain              string    `json:"domain"`
	MaxDepth            int       `json:"max_depth"`
	LevelsRecursed      int       `json:"levels_recursed"`
	ThreadsUsed         int       `json:"threads_used"`
	WordsProcessed      int       `json:"words_processed"`
	CandidatesProcessed int       `json:"candidates_processed"`
	HitsFound           int       `json:"hits_found"`
	TimeStarted         time.Time `json:"time_started"`
	TimeTaken           string    `json:"time_taken"`
	WordlistFile        string    `json:"wordlist_file,omitempty"`
	ResolverListFile    string    `json:"resolver_list_file,omitempty"`
	Results             []Answer  `json:"results"`
}

// WriteJSONFile stores run metadata and answers as indented JSON.
func WriteJSONFile(results []Answer, stats Stats, opts Options, filename string) error {
	if filename == "" {
		fmt.Println("No filename provided, defaulting to 'results.json'")
		filename = "results.json"
	}

	outputData := Output{
		Domain:              opts.Domain,
		MaxDepth:            stats.MaxDepth,
		LevelsRecursed:      stats.LevelsRecursed,
		ThreadsUsed:         stats.ThreadsUsed,
		WordsProcessed:      stats.WordsProcessed,
		CandidatesProcessed: stats.CandidatesProcessed,
		HitsFound:           stats.HitsFound,
		TimeStarted:         stats.TimeStarted,
		TimeTaken:           stats.TimeTaken.String(),
		WordlistFile:        opts.WordlistFile,
		ResolverListFile:    opts.ResolverListFile,
		Results:             results,
	}

	jsonData, err := json.MarshalIndent(outputData, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling results to JSON: %w", err)
	}

	if err := os.WriteFile(filename, jsonData, 0644); err != nil {
		return fmt.Errorf("writing JSON file %s: %w", filename, err)
	}

	fmt.Println("Results written to", filename)

	return nil
}
