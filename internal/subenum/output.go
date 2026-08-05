package subenum

import "fmt"

func PrintResults(results []string) {
	fmt.Println("Results:")
	for _, result := range results {
		fmt.Println(result)
	}
}
