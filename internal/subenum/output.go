package subenum

import "fmt"

// Result struct as defined in enumerator.go
func PrintResults(results []Result) {
	fmt.Println("Results:")
	for _, result := range results {
		fmt.Println("Domain:", result.Domain)
		fmt.Println("  Records:", result.Records)
		fmt.Println("--------------------------------")
	}
}

// Stats struct as defined in enumerator.go
func PrintStats(stats Stats) {
	fmt.Println("Stats:")
	fmt.Println("Time taken:", stats.TimeTaken)
	fmt.Println("Words processed:", stats.WordsProcessed)
	fmt.Println("Hits found:", stats.HitsFound)
}
