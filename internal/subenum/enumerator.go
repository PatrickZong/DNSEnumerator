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

// Max retries and delay between retries (up to 3 total tries)
const (
	maxTaskRetries = 2
	retryBaseDelay = 150 * time.Millisecond
)

// badResolvers is a map of resolvers that have failed to resolve a domain
// the value is the number of times the resolver has failed
var badResolvers = make(map[string]int)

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
				if answer, ok := task(j.word, opts.Domain, j.index, resolvers, wildcard); ok {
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
// and the answer was not a wildcard false positive. Failures are
// retried up to maxTaskRetries times with exponential backoff, rotating to
// the next resolver when possible.
func task(word, domain string, jobIndex int, resolvers []string, wildcard WildcardInfo) (Answer, bool) {
	fqdn := buildFQDN(word, domain)

	var lastErr error
	for attempt := 0; attempt <= maxTaskRetries; attempt++ {
		if attempt > 0 {
			delay := retryBaseDelay << (attempt - 1)
			fmt.Printf("Retrying %s (attempt %d/%d) after %s\n", fqdn, attempt+1, maxTaskRetries+1, delay)
			time.Sleep(delay)
		}

		resolver := pickResolver(resolvers, jobIndex+attempt*2)

		records, err := lookupWithWildcard(fqdn, resolver, wildcard)
		if err != nil {
			lastErr = err
			badResolvers[resolver]++ // increment the number of times the resolver has failed
			continue
		}
		// Wildcard false positive or NXDOMAIN — not a transport error; do not retry.
		if len(records) == 0 {
			return Answer{}, false
		}
		return Answer{Domain: fqdn, Records: records}, true
	}

	fmt.Printf("Skipping %s after %d attempts: %v\n", fqdn, maxTaskRetries+1, lastErr)
	return Answer{}, false
}

// lookupWithWildcard runs the A-record catch-all precheck when needed, then a
// full lookup. A nil error with empty records means "not a hit" (NXDOMAIN or
// wildcard match). A non-nil error is a transport failure worth retrying.
func lookupWithWildcard(fqdn, resolver string, wildcard WildcardInfo) ([]Record, error) {
	if wildcard.Detected {
		aRecords, err := lookupA(fqdn, resolver)
		if err != nil {
			return nil, err
		}
		if matchesWildcardA(wildcard, aRecords) {
			return nil, nil
		}
	}
	return lookup(fqdn, resolver)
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
	fmt.Println(logPrefix, fqdn, "via", resolver)
	client := new(dns.Client)
	client.Timeout = 3 * time.Second // 3 second timeout per domain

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
