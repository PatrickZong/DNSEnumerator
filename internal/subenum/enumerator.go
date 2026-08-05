package subenum

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/miekg/dns"
)

// defaultResolver is used if the user didn't provide their own resolver list.
// 8.8.8.8 is Google's public DNS server.
const defaultResolver = "8.8.8.8:53"

func Run(opts Options) ([]string, error) {
	words, err := loadWords(opts.Wordlist, opts.WordlistFile)
	if err != nil {
		return nil, err
	}

	if len(words) == 0 {
		return nil, fmt.Errorf("the wordlist is empty")
	}

	var results []string

	// Look up one candidate at a time. The threads option can be used here
	// later when concurrency is added.
	for _, word := range words {
		// Build the FQDN for the current word
		fqdn := buildFQDN(word, opts.Domain)

		// Lookup the A record for the FQDN
		ips, err := lookupA(fqdn, defaultResolver)
		if err != nil {
			return nil, fmt.Errorf("looking up %s: %w", fqdn, err)
		}

		// A candidate is a result only when it has at least one A record.
		if len(ips) > 0 {
			results = append(results, fqdn)
		}
	}

	return results, nil
}

// loadWords combines words supplied directly and words read from a file.
// Inline words may be separated by commas or whitespace. The file should
// contain one word per line.
func loadWords(inlineWords, wordlistFile string) ([]string, error) {
	fmt.Println("Reading inline words...")

	// First populate words with inline words
	words := strings.FieldsFunc(inlineWords, func(r rune) bool {
		return r == ',' || r == ' '
	})
	if len(words) == 0 {
		fmt.Println("No inline words provided")
	}

	if wordlistFile == "" {
		fmt.Println("No wordlist file provided")
		return words, nil
	}

	fmt.Println("Reading wordlist file...")
	file, err := os.Open(wordlistFile)
	if err != nil {
		return nil, fmt.Errorf("opening wordlist file: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	// TODO: Change to use a channel for concurrent scanning
	for scanner.Scan() {
		word := strings.TrimSpace(scanner.Text())
		if word != "" {
			fmt.Println("Adding word:", word)
			words = append(words, word)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("reading wordlist file: %w", err)
	}

	return words, nil
}

// lookupA performs a single DNS "A record" query for domain against the given
// resolver (host:port form, e.g. "8.8.8.8:53"). It returns the IPv4 addresses
// found, or an empty slice if the domain doesn't resolve (not an error — a
// domain with no records just isn't a hit).
func lookupA(fqdn string, resolver string) ([]string, error) {
	client := new(dns.Client)

	msg := new(dns.Msg)
	// dns.Fqdn makes sure the domain ends with a trailing dot, which is the
	// "fully qualified" form DNS servers expect (e.g. "example.com." not "example.com").
	msg.SetQuestion(dns.Fqdn(fqdn), dns.TypeA)
	msg.RecursionDesired = true

	// Exchange sends the query and waits for the response. The second return
	// value (round-trip time) isn't needed here, so it's discarded.
	resp, _, err := client.Exchange(msg, resolver)
	if err != nil {
		return nil, err
	}

	// Rcode is the DNS response code. RcodeSuccess just means "the server
	// answered without an error" — it does NOT mean records were found.
	// NXDOMAIN (domain doesn't exist) shows up here too, and that's expected,
	// not an error condition — it just means no hit.
	if resp.Rcode != dns.RcodeSuccess {
		fmt.Println("No A record found for", fqdn)
		return nil, nil
	}

	var ips []string
	for _, answer := range resp.Answer {
		// resp.Answer is a slice of dns.RR (Resource Record), which is an
		// interface — could be an A record, AAAA, CNAME, etc. We only care
		// about A records (IPv4 addresses) right now, so we type-assert.
		if aRecord, ok := answer.(*dns.A); ok {
			ips = append(ips, aRecord.A.String())
		}
	}

	return ips, nil
}
