package subenum

import (
	"fmt"
)

func Run(opts Options) ([]string, error) {
	fmt.Printf("Running enumerator for %s (depth=%d, threads=%d)\n", opts.Domain, opts.Depth, opts.Threads)

	if opts.ResolverListFile != "" {
		fmt.Printf("Using resolver list: %s\n", opts.ResolverListFile)
	}

	return nil, nil
}
