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

// job - one wordlist entry to look up under a parent domain, with wildcard info
type job struct {
	index    int          // index of the word in the wordlist
	word     string       // word to look up
	parent   string       // parent domain to look up under
	wildcard WildcardInfo // wildcard info for the parent domain
}

// Record struct (a 'hit') to store each record type and value
type Record struct {
	Type     string `json:"type"`               // A, AAAA, CNAME, MX, TXT, NS
	Value    string `json:"value"`              // IP, domain name, etc.
	Priority int    `json:"priority,omitempty"` // only for MX records
}

// Answer struct to store the results of the enumeration
type Answer struct {
	Domain       string    `json:"domain"`
	ParentDomain string    `json:"parent_domain"`
	Depth        int       `json:"depth"`
	Resolver     string    `json:"resolver"`
	Records      []Record  `json:"records"`
	Timestamp    time.Time `json:"timestamp"`
}

// Stats struct to store the results of the enumeration
type Stats struct {
	TimeStarted         time.Time
	TimeTaken           time.Duration
	MaxDepth            int // configured max levels for this run (after clamping)
	LevelsRecursed      int // actual levels recursed (could be less than MaxDepth if some parents failed)
	ThreadsUsed         int
	WordsProcessed      int
	CandidatesProcessed int
	HitsFound           int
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

// Max retries and delay between retries (up to 3 total tries)
// maxDepth caps recursive enumeration levels
const (
	maxTaskRetries = 2
	retryBaseDelay = 150 * time.Millisecond
	maxDepth       = 5
)

// Run performs multi-level subdomain enumeration and returns hits plus run stats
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

	threads := opts.Threads
	if threads <= 0 {
		threads = 1
	}

	depth := opts.Depth
	if depth <= 0 {
		depth = 1
	}
	if depth > maxDepth {
		fmt.Printf("Depth %d exceeds max of %d; capping to %d\n", depth, maxDepth, maxDepth)
		depth = maxDepth
	}

	// Level-by-level (BFS): depth 1 enumerates under the root; each later
	// level reuses the same wordlist under every hit from the previous level.
	parents := []string{opts.Domain}
	// Creates a map of seen domains to avoid duplicates
	// Initialize with the root domain
	seen := map[string]struct{}{opts.Domain: {}}
	// All results from all levels
	var results []Answer
	candidatesProcessed := 0
	levelsRecursed := 0

	for level := 1; level <= depth; level++ {
		if len(parents) == 0 {
			break
		}

		fmt.Printf("Depth %d/%d — enumerating %d parent(s)\n", level, depth, len(parents))

		levelHits, err := runOneLevel(parents, words, threads, resolvers, level)
		// If the level fails, log the error and break out of the loop instead of discarding
		// all results found so far
		if err != nil {
			fmt.Printf("Level %d failed (%v); returning results found so far\n", level, err)
			break // keep whatever's already in results, stop recursing further
		}
		levelsRecursed = level
		candidatesProcessed += len(words) * len(parents)

		var nextParents []string
		for _, answer := range levelHits {
			if _, exists := seen[answer.Domain]; exists {
				// Skips the domain if it has already been seen
				continue
			}

			// Marks the domain as seen
			seen[answer.Domain] = struct{}{}
			// Adds the answer to the results
			results = append(results, answer)
			// If not at the deepest level, add the hit's domain to the next level's parents list
			if level < depth {
				nextParents = append(nextParents, answer.Domain)
			}
		}
		parents = nextParents
	}

	elapsed := time.Since(start)
	stats := Stats{
		TimeStarted:         start.UTC(),
		TimeTaken:           elapsed,
		MaxDepth:            maxDepth,
		LevelsRecursed:      levelsRecursed,
		ThreadsUsed:         threads,
		WordsProcessed:      len(words),
		CandidatesProcessed: candidatesProcessed,
		HitsFound:           len(results),
	}

	return results, stats, nil
}

// runOneLevel brute-forces the wordlist under each parent in parallel.
// Wildcard detection runs once per parent before its candidates are queued.
// If a wildcard probe fails, that parent is treated as having no catch-all
// (prefer possible false positives over skipping real hits).
func runOneLevel(parents, words []string, threads int, resolvers []string, level int) ([]Answer, error) {
	// Per-parent catch-all fingerprint
	wildcards := make(map[string]WildcardInfo, len(parents))
	for _, parent := range parents {
		wildcard, err := detectWildcard(parent, resolvers[0])
		// If the wildcard detection fails, log the error and assume no wildcard match
		if err != nil {
			fmt.Printf("Wildcard detection failed for %s (%v); treating as no wildcard\n", parent, err)
			wildcard = WildcardInfo{} // Detected=false — no catch-all filtering
		}
		wildcards[parent] = wildcard
	}

	jobs := make(chan job)
	// Channel workers writes answers to
	hits := make(chan Answer)

	// Fixed-size worker pool: each goroutine pulls jobs until the channel closes.
	var wg sync.WaitGroup
	// Creates threads number of workers
	for i := 0; i < threads; i++ {
		wg.Add(1)
		// Launches a goroutine in background
		go func() {
			defer wg.Done()
			// Waits for a job to be available on the jobs channel
			for j := range jobs {
				if answer, ok := task(j.word, j.parent, j.index, resolvers, j.wildcard); ok {
					answer.Depth = level
					// Sends the answer to the hits channel
					hits <- answer
				}
			}
		}()
	}

	// Feeds work into the jobs channel for workers to process
	go func() {
		index := 0
		// For each parent, add all words to the jobs channel
		for _, parent := range parents {
			// Get the wildcard info for the parent
			wildcard := wildcards[parent]
			for _, word := range words {
				// Creates a new job struct and sends it to the jobs channel
				jobs <- job{index: index, word: word, parent: parent, wildcard: wildcard}
				index++
			}
		}
		// Tells the workers to stop processing jobs
		close(jobs)
	}()

	// Wait for all jobs to complete and close the hits channel - collects results
	go func() {
		wg.Wait()
		close(hits)
	}()

	// Collects results from the hits channel
	var levelHits []Answer
	// Reads answers from the hits channel
	for answer := range hits {
		levelHits = append(levelHits, answer)
	}
	return levelHits, nil
}

// task looks up one word under (parent) domain. ok is true if records are found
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
			continue
		}
		// Wildcard false positive or NXDOMAIN — not a transport error; do not retry.
		if len(records) == 0 {
			return Answer{}, false
		}
		return Answer{
			Domain:       fqdn,
			ParentDomain: domain,
			Resolver:     resolver,
			Timestamp:    time.Now().UTC(),
			Records:      records,
		}, true
	}

	fmt.Printf("Skipping %s after %d attempts: %v\n", fqdn, maxTaskRetries+1, lastErr)
	return Answer{}, false
}

// lookupWithWildcard runs the A-record catch-all precheck when needed, then a
// full lookup. A nil means "not a hit" (NXDOMAIN or
// wildcard match). A non-nil error is a transport failure - should retry
func lookupWithWildcard(fqdn, resolver string, wildcard WildcardInfo) ([]Record, error) {
	if wildcard.Detected {
		// Run the A-record catch-all precheck
		aRecords, err := lookupA(fqdn, resolver)
		if err != nil {
			return nil, err
		}
		// If the precheck matches wildcard, return nil (same fingerprint as wildcard - treated as no hit)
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
	// words var contains all words from inlineWords and wordlistFile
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

// lookup queries fqdn for A, AAAA, CNAME, MX, TXT, and NS against the given
// resolver. It returns formatted records for every answer found,
// or an empty slice if none resolve.
// empty result + nil error = no hit, don't retry; non-nil error = transport failure, do retry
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

	// RcodeSuccess means the server answered without error — not that records exist.
	// NXDOMAIN is a definitive "no such name" → empty result, don't retry.
	// SERVFAIL/REFUSED/etc. are transient or resolver problems → error so task retries.
	switch resp.Rcode {
	case dns.RcodeSuccess:
		// continue below
	case dns.RcodeNameError:
		return nil, nil
	default:
		return nil, fmt.Errorf("DNS %s for %s via %s: %s",
			dns.TypeToString[qtype], fqdn, resolver, dns.RcodeToString[resp.Rcode])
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
