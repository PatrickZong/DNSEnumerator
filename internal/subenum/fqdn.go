package subenum

import "fmt"

// Helper function to build FQDN by concatenating a word and a parent domain.
// by concatenating a word and a parent domain.
// Returns: the FQDN as a string.

func buildFQDN(word, parent string) string {
	// fmt.Sprintf is used to format and return a string instead of printing it
	return fmt.Sprintf("%s.%s", word, parent)
}
