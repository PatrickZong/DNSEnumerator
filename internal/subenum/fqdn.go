package subenum

import "fmt"

// buildFQDN joins a word label with its parent domain (e.g. "www" + "example.com").
func buildFQDN(word, parent string) string {
	// fmt.Sprintf is used to format and return a string instead of printing it
	return fmt.Sprintf("%s.%s", word, parent)
}
