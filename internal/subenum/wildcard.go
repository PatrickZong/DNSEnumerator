package subenum

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// Number of random subdomains to probe when checking for a wildcard DNS record.
const wildcardProbeCount = 3

// defaultRandomLabel is the default random label to use when generating a random label fails
const defaultRandomLabel = "30v04u2094vu204uv204vun"

// WildcardInfo holds the result of a wildcard DNS check. When Detected is true,
// AFingerprint is the signature of A records returned for random probes;
// candidates whose A answers match it are skipped without a full lookup.
type WildcardInfo struct {
	Detected     bool
	AFingerprint string
}

// detectWildcard tries a few random, made-up subdomain names under domain and
// asks only for A records. If at least two of those names come
// back with an IP, and they all come back with the same IPs, assume the domain has a wildcard (*).
// domain as having a catch-all wildcard (*).
func detectWildcard(domain, resolver string) (WildcardInfo, error) {
	fmt.Println("Checking for wildcard DNS on", domain)

	var fingerprints []string
	for i := 0; i < wildcardProbeCount; i++ {
		label, err := randomLabel()
		if err != nil {
			fmt.Println("Generating random label failed; using default:", err)
			label = defaultRandomLabel + strconv.Itoa(i)
		}

		fqdn := buildFQDN(label, domain)
		records, err := lookupA(fqdn, resolver)
		if err != nil {
			fmt.Println("Wildcard probe failed, skipping:", fqdn, err)
			continue // don't abort all wildcard probes, just skip this one
		}
		if len(records) == 0 {
			continue
		}
		fingerprints = append(fingerprints, recordFingerprint(records))
	}

	if len(fingerprints) < 2 {
		fmt.Println("No wildcard DNS detected for: ", domain)
		return WildcardInfo{}, nil
	}

	// All names that returned an IP must agree. If one is different, it might
	// just be a fluke — don't treat that as a catch-all.
	first := fingerprints[0]
	for _, fp := range fingerprints[1:] {
		if fp != first {
			fmt.Println("Inconsistent wildcard probes for: ", domain, "; treating as no wildcard")
			return WildcardInfo{}, nil
		}
	}

	fmt.Println("Wildcard DNS detected for: ", domain, "; A records precheck will skip catch-all matches")
	return WildcardInfo{Detected: true, AFingerprint: first}, nil
}

// matchesWildcardA is true when aRecords has the same IPs as the catch-all
func matchesWildcardA(info WildcardInfo, aRecords []Record) bool {
	if !info.Detected || len(aRecords) == 0 {
		return false
	}
	newAFingerprint := recordFingerprint(aRecords)
	return newAFingerprint == info.AFingerprint
}

// recordFingerprint turns a list of DNS records into one comparable string
func recordFingerprint(records []Record) string {
	parts := make([]string, 0, len(records))
	for _, r := range records {
		if r.Type == "MX" {
			parts = append(parts, fmt.Sprintf("%s|%s|%d", r.Type, r.Value, r.Priority))
		} else {
			parts = append(parts, fmt.Sprintf("%s|%s", r.Type, r.Value))
		}
	}
	// Ignore order of records
	sort.Strings(parts)
	return strings.Join(parts, ";")
}

// randomLabel returns a random 16-character name unlikely to be a real subdomain
func randomLabel() (string, error) {
	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}
