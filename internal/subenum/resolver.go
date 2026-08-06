package subenum

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
)

// Default resolver is Google's public DNS server.
const defaultResolver = "8.8.8.8:53"

// loadResolvers loads resolvers from a file.
func loadResolvers(resolverListFile string) ([]string, error) {
	if resolverListFile == "" {
		fmt.Println("No resolver list file provided, using default resolver:", defaultResolver)
		return []string{defaultResolver}, nil
	}

	fmt.Println("Loading resolvers from file...")
	file, err := os.Open(resolverListFile)
	// If there's an error reading the file, use the default resolver
	if err != nil {
		return nil, fmt.Errorf("opening resolver list file: %w", err)
	}
	defer file.Close()

	var resolvers []string

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		resolver := strings.TrimSpace(scanner.Text())
		// Filter out empty lines and comments
		if resolver == "" || strings.HasPrefix(resolver, "#") {
			continue
		}
		resolvers = append(resolvers, normalizeResolver(resolver))
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("reading resolver list file: %w", err)
	}

	if len(resolvers) == 0 {
		fmt.Println("No resolvers found in the file, using default resolver:", defaultResolver)
		return []string{defaultResolver}, nil
	}

	fmt.Println("Loaded", len(resolvers), "resolvers")

	return resolvers, nil
}

// normalizeResolver ensures a resolver string is in host:port form
func normalizeResolver(addr string) string {
	if _, _, err := net.SplitHostPort(addr); err != nil {
		// Defaults to port 53 if no port is provided
		return net.JoinHostPort(addr, "53")
	}
	return addr
}

// pickResolver returns the resolver at the given index, cycling through the list
func pickResolver(resolvers []string, i int) string {
	if len(resolvers) == 0 {
		return defaultResolver
	}
	// Using remainder cycles through the list evenly
	index := i % len(resolvers)
	return resolvers[index]
}

// ReturnBadResolvers returns the bad resolvers
func ReturnBadResolvers() map[string]int {
	return badResolvers
}
