# `subenum` command — high-level summary

The **`subenum`** subcommand discovers hostnames under a target domain by combining a wordlist with DNS lookups. It is registered from `cmd/subenum.go` via `CLI.InitDNSEnumCommand()` and invoked as:

```bash
go run main.go subenum --domain example.com [flags]
```

## Role of `cmd/subenum.go`

The file is a thin **Cobra CLI adapter**. It does not implement enumeration logic itself. Responsibilities:

1. Define the `subenum` command (name, short/long help text).
2. Declare and document CLI flags.
3. Read flag values into an `internal/subenum.Options` struct.
4. Validate that at least one word source is available (`--wordlist` and/or `--wordlistFile`).
5. Call `subenum.Run(opts)`, then print results and stats to stdout.
6. Optionally write structured JSON when `--outputFile` is set.

All DNS brute-force, concurrency, recursion, and wildcard handling live in **`internal/subenum`**.

## End-to-end flow

```mermaid
flowchart TD
  CLI[cmd/subenum.go] --> Run[subenum.Run]
  Run --> Words[loadWords]
  Run --> Resolvers[loadResolvers]
  Run --> BFS[BFS by depth level]
  BFS --> Level[runOneLevel per level]
  Level --> Wildcard[detectWildcard per parent]
  Level --> Pool[Worker pool: task per word × parent]
  Pool --> DNS[lookupWithWildcard / lookup]
  Run --> Out[PrintResults / PrintStats / WriteJSONFile]
```

1. **Wordlist** — Words come from `--wordlist` (comma- or space-separated) and/or lines from `--wordlistFile`. Both can be combined.
2. **Resolvers** — From `--resolverListFile`, or default `8.8.8.8:53` if omitted. Resolvers rotate on retries.
3. **Recursion (`--depth`)** — Enumeration runs level-by-level (BFS). Level 1 tries `word.example.com`. If `--depth` > 1, each **new hit** becomes a parent for the next level (e.g. `word2.mail.example.com`). Depth is clamped to a maximum of 5. Duplicates are skipped via a seen set.
4. **Concurrency (`--threads`)** — Each level uses a fixed worker pool; jobs are `(word, parent)` pairs for that level.
5. **Wildcard filtering** — Before brute force, each parent gets a catch-all probe (random labels). If a wildcard is detected, candidate A records matching the wildcard fingerprint are treated as non-hits to reduce false positives.
6. **DNS hits** — For each candidate FQDN, the tool queries A, AAAA, CNAME, MX, TXT, and NS. NXDOMAIN and wildcard matches are not retried; transport/DNS errors retry with backoff (up to 3 attempts).
7. **Output** — Human-readable results and statistics on stdout; optional JSON file with metadata and all `Answer` records for downstream pipelines (e.g. knowledge graph import).

## CLI flags

| Flag | Required | Default | Purpose |
|------|----------|---------|---------|
| `--domain` | Yes | — | Root domain to enumerate |
| `--wordlist` | No* | — | Inline words (comma/space separated) |
| `--wordlistFile` | No* | `configs/discover/dns/subdomain/wordlist-test.txt` | File with one word per line |
| `--resolverListFile` | No | — | Custom DNS resolvers (one per line) |
| `--depth` | No | `1` | How many subdomain levels to recurse (max 5) |
| `--threads` | No | `1` | Concurrent lookup workers |
| `--outputFile` | No | — | Write JSON; bare `--outputFile` → `results.json` |

\*At least one of `--wordlist` or `--wordlistFile` must be usable; the default wordlist file satisfies this when not overridden.

## Key types and files (implementation map)

| Area | Package / file |
|------|----------------|
| CLI wiring | `cmd/subenum.go` |
| Options | `internal/subenum/options.go` |
| Main loop, workers, DNS lookup | `internal/subenum/enumerator.go` |
| Resolvers | `internal/subenum/resolver.go` |
| Wildcard detection | `internal/subenum/wildcard.go` |
| FQDN construction | `internal/subenum/fqdn.go` |
| Stdout + JSON export | `internal/subenum/output.go` |

## Failure and partial results

- If a recursion **level** fails entirely, the run logs the error, returns hits collected so far, and stops going deeper.
- Individual lookup failures after retries are skipped with a log line; the run continues.
- Wildcard detection failure for a parent disables catch-all filtering for that parent only (enumeration still runs).

## Example

```bash
go run main.go subenum \
  --domain example.com \
  --wordlist "www,api" \
  --depth 2 \
  --threads 10 \
  --outputFile results.json
```

This enumerates `www` and `api` (plus file words) under `example.com`, then reuses the same wordlist under any discovered subdomains for depth 2, prints hits and stats, and writes `results.json`.
