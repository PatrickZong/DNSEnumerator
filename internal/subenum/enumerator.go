package subenum

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/miekg/dns"
)

// job is one wordlist entry to look up.
type job struct {
	index int
	word  string
}

// Record struct to store each record type and value
type Record struct {
	Type     string `json:"type"`               // A, AAAA, CNAME, MX, TXT, NS
	Value    string `json:"value"`              // IP, domain name, etc.
	Priority int    `json:"priority,omitempty"` // only for MX records
}

// Answer struct to store the results of the enumeration
type Answer struct {
	Domain  string   `json:"domain"`
	Records []Record `json:"records"`
}

// Stats struct to store the results of the enumeration
type Stats struct {
	TimeTaken      time.Duration
	ThreadsUsed    int
	WordsProcessed int
	HitsFound      int
}

func Run(opts Options) ([]Answer, Stats, error) {
	// Start timer
	start := time.Now()

	words, err := loadWords(opts.Wordlist, opts.WordlistFile)
	if err != nil {
		return nil, Stats{}, err
	}

	if len(words) == 0 {
		return nil, Stats{}, fmt.Errorf("the wordlist is empty")
	}

	resolvers, err := loadResolvers(opts.ResolverListFile)
	if err != nil {
		return nil, Stats{}, err
	}

	// Check for a catch-all (*) before walking the wordlist.
	wildcard, err := detectWildcard(opts.Domain, resolvers[0])
	if err != nil {
		return nil, Stats{}, err
	}

	threads := opts.Threads
	if threads <= 0 {
		threads = 1
	}

	jobs := make(chan job)
	hits := make(chan Answer)

	var wg sync.WaitGroup

	for i := 0; i < threads; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				resolver := pickResolver(resolvers, j.index)
				if answer, ok := task(j.word, opts.Domain, resolver, wildcard); ok {
					hits <- answer
				}
			}
		}()
	}

	// Send jobs to the workers
	go func() {
		for i, word := range words {
			jobs <- job{index: i, word: word}
		}
		close(jobs)
	}()

	// Close the hits channel when all workers are done
	go func() {
		wg.Wait()
		close(hits)
	}()

	var results []Answer
	for answer := range hits {
		results = append(results, answer)
	}

	elapsed := time.Since(start)
	stats := Stats{
		TimeTaken:      elapsed,
		ThreadsUsed:    threads,
		WordsProcessed: len(words),
		HitsFound:      len(results),
	}

	return results, stats, nil
}

// task looks up one word under domain. ok is true when records were found
// and the answer was not a wildcard false positive.
func task(word, domain, resolver string, wildcard WildcardInfo) (Answer, bool) {
	fmt.Println("Using resolver:", resolver)
	fqdn := buildFQDN(word, domain)

	// If the domain has a catch-all, do a quick IP-only check first.
	// Same IPs as the catch-all → skip. Different IPs → full lookup.
	if wildcard.Detected {
		aRecords, err := lookupA(fqdn, resolver)
		if err != nil {
			fmt.Printf("Skipping %s (A records precheck failed): %v\n", fqdn, err)
			return Answer{}, false
		}
		if matchesWildcardA(wildcard, aRecords) {
			return Answer{}, false
		}
	}

	records, err := lookup(fqdn, resolver)
	if err != nil {
		fmt.Printf("Skipping %s: %v\n", fqdn, err)
		return Answer{}, false
	}
	if len(records) == 0 {
		return Answer{}, false
	}

	return Answer{Domain: fqdn, Records: records}, true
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
	} else {
		fmt.Println("Inline words added:", strings.Join(words, ", "))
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
			words = append(words, word)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("reading wordlist file: %w", err)
	}

	return words, nil
}

// recordTypes are the DNS types that count as a hit for a candidate subdomain.
var recordTypes = []uint16{
	dns.TypeA,
	dns.TypeAAAA,
	dns.TypeCNAME,
	dns.TypeMX,
	dns.TypeTXT,
	dns.TypeNS,
}

// lookup queries fqdn for A, AAAA, CNAME, MX, TXT, and NS against the given
// resolver (host:port form, e.g. "8.8.8.8:53"). It returns formatted records
// for every answer found, or an empty slice if none resolve (not an error —
// a domain with no records just isn't a hit).
func lookup(fqdn string, resolver string) ([]Record, error) {
	return lookupAllTypes(fqdn, resolver, recordTypes, "Looking up records for")
}

// lookupA queries only A records — used for catch-all check and prechecks.
func lookupA(fqdn string, resolver string) ([]Record, error) {
	return lookupAllTypes(fqdn, resolver, []uint16{dns.TypeA}, "A records precheck for: ")
}

// lookupAllTypes queries fqdn for the given DNS query types
func lookupAllTypes(fqdn, resolver string, qtypes []uint16, logPrefix string) ([]Record, error) {
	fmt.Println(logPrefix, fqdn)
	client := new(dns.Client)
	client.Timeout = 5 * time.Second // 5 second timeout per domain

	var records []Record
	for _, qtype := range qtypes {
		found, err := lookupType(client, fqdn, resolver, qtype)
		if err != nil {
			return nil, err
		}
		records = append(records, found...)
	}

	if len(records) == 0 {
		fmt.Println("No records found for", fqdn)
	}

	return records, nil
}

// lookupType performs a single DNS query of the given type and returns any
// matching answers as Record structs.
func lookupType(client *dns.Client, fqdn, resolver string, qtype uint16) ([]Record, error) {
	msg := new(dns.Msg)
	// dns.Fqdn makes sure the domain ends with a trailing dot, which is the
	// "fully qualified" form DNS servers expect (e.g. "example.com." not "example.com").
	msg.SetQuestion(dns.Fqdn(fqdn), qtype)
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
		return nil, nil
	}

	var records []Record
	for _, answer := range resp.Answer {
		// Only keep records that match the type we asked for. Recursive
		// answers for A/AAAA can also include intermediate CNAMEs; those are
		// collected when we query TypeCNAME separately.
		if answer.Header().Rrtype != qtype {
			continue
		}
		// 'formatted' var only scoped to if block
		if formatted, ok := formatRecord(answer); ok {
			records = append(records, formatted)
		}
	}

	return records, nil
}

// formatRecord turns a DNS resource record into a Record struct.
func formatRecord(rr dns.RR) (Record, bool) {
	switch r := rr.(type) {
	case *dns.A:
		return Record{Type: "A", Value: r.A.String()}, true
	case *dns.AAAA:
		return Record{Type: "AAAA", Value: r.AAAA.String()}, true
	case *dns.CNAME:
		return Record{Type: "CNAME", Value: r.Target}, true
	case *dns.MX:
		return Record{Type: "MX", Value: r.Mx, Priority: int(r.Preference)}, true
	case *dns.TXT:
		return Record{Type: "TXT", Value: strings.Join(r.Txt, "")}, true
	case *dns.NS:
		return Record{Type: "NS", Value: r.Ns}, true
	default:
		return Record{}, false
	}
}
