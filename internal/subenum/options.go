package subenum

// Options holds configuration for subdomain enumeration.
type Options struct {
	Domain           string
	Wordlist         string
	WordlistFile     string
	ResolverListFile string
	Depth            int
	Threads          int
	OutputFile       string
}
