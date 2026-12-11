# DNSEnumerator

A Go CLI for DNS subdomain enumeration and discovery, built with Cobra.

The project scaffolding (Cobra CLI structure, godel and Docker setup) started from a Go/Cobra CLI starter template.

## Prerequisites

- **Go 1.24.2 or later** - [Download](https://go.dev/dl/)
- **Docker** (optional, for containerized builds) - [Download](https://www.docker.com/products/docker-desktop)

## Getting Started

### Clone the Repository

```bash
git clone https://github.com/PatrickZong/DNSEnumerator.git
cd DNSEnumerator
```

### Verify Everything Works

**New to Go?** Don't worry! Here are three easy ways to run this project, from simplest to most advanced:

#### Option 1: Run Directly (Easiest - No Build Required)

This is the fastest way to test your changes. Go will compile and run the code for you automatically:

```bash
go run main.go subenum --domain example.com --wordlist "www,mail,api"
```

**When to use this:** Testing changes quickly during development. No need to build a binary first.

**Output:**
```bash
Enumerating subdomains for example.com
...
Results:
--------
Domain: www.example.com (1)
Parent Domain: example.com | Resolver: 8.8.8.8:53 | Timestamp: 2026-12-11T08:18:14Z (UTC)
  -  A | 172.66.147.243
  -  A | 104.20.23.154
  -  AAAA | 2606:4700:10::6814:179a
  -  AAAA | 2606:4700:10::ac42:93f3
--------------------------------

Statistics:
-----------
Time taken: 378.5028ms
Max Depth: 1
Levels Recursed: 1
Threads used: 1
Words processed: 3
Candidates processed: 3
Hits found: 1
-----------
```

#### Option 2: Build with godelw (Recommended for Testing)

This project includes `godelw`, a Go development tool that handles building, testing, and linting. This is the recommended way to build:

```bash
./godelw build
```

This creates binaries for multiple platforms at `./out/build/<binary-name>/<version>/<os>-<arch>/<binary-name>`

On a Mac with Apple Silicon (M1/M2/M3), you'll find:
```
./out/build/dnsenumerator/0.0.0.dirty/darwin-arm64/dnsenumerator
```

On Linux with AMD64:
```
./out/build/dnsenumerator/0.0.0.dirty/linux-amd64/dnsenumerator
```

On Windows with AMD64:
```
./out/build/dnsenumerator/0.0.0.dirty/windows-amd64/dnsenumerator.exe
```

**To run it:**
```bash
# Mac Apple Silicon example
./out/build/dnsenumerator/0.0.0.dirty/darwin-arm64/dnsenumerator subenum --domain example.com

# Or navigate to the directory
cd ./out/build/dnsenumerator/0.0.0.dirty/darwin-arm64/
./dnsenumerator subenum --domain example.com
```

**When to use this:** When you want to create a production-ready binary with proper versioning and test it locally. This also builds for multiple platforms at once!

#### Option 3: Build with Standard Go Tools

If you prefer using standard Go commands:

```bash
go build -o dnsenumerator .
```

This creates a binary named `dnsenumerator` in the current directory.

**To run it:**
```bash
./dnsenumerator subenum --domain example.com
```

**When to use this:** If you're comfortable with Go and want direct control over the build process.

### Install Dependencies (Usually Not Needed)

Go automatically downloads dependencies when you run or build. However, if you want to pre-download them:

```bash
go mod download
```

The `vendor` directory contains vendored copies of all dependencies, so you can build offline if needed.

## Running the CLI

Once you have a binary (from any build method above), you can explore all available commands:

```bash
./dnsenumerator help
./dnsenumerator version
./dnsenumerator subenum --domain example.com
```

**Note:** If you used `./godelw build`, find the binary at:
- Mac M1/M2/M3: `./out/build/dnsenumerator/0.0.0.dirty/darwin-arm64/dnsenumerator`
- Linux: `./out/build/dnsenumerator/0.0.0.dirty/linux-amd64/dnsenumerator`
- Windows: `./out/build/dnsenumerator/0.0.0.dirty/windows-amd64/dnsenumerator.exe`

### Subdomain enumeration (`subenum`)

Brute-force DNS subdomain discovery for a target domain. Provide words inline and/or via a wordlist file, optionally recurse into discoveries, and write JSON for downstream use (e.g. a knowledge graph).

```bash
# Quick run with the default test wordlist
go run main.go subenum --domain example.com

# Inline words, recursion, concurrency, and JSON output
go run main.go subenum \
  --domain example.com \
  --wordlist "www,mail,api" \
  --wordlistFile configs/discover/dns/subdomain/wordlist-500.txt \
  --resolverListFile configs/discover/dns/resolvers.txt \
  --depth 2 \
  --threads 10 \
  --outputFile
```

| Flag | Description |
|------|-------------|
| `--domain` | Target domain (required) |
| `--wordlist` | Comma/space-separated words to try |
| `--wordlistFile` | Path to a wordlist file (default: `configs/discover/dns/subdomain/wordlist-test.txt`) |
| `--resolverListFile` | Resolvers file (default resolver: `8.8.8.8:53`) |
| `--depth` | Recursion levels under the root (`1` = root only; max `5`) |
| `--threads` | Worker concurrency (default `1`) |
| `--outputFile` | Write JSON results; bare `--outputFile` writes `results.json` |

At least one of `--wordlist` or `--wordlistFile` must be set (the default wordlist file satisfies this).

## Docker (Optional)

**What is Docker?** Docker packages your application and all its dependencies into a container, making it easy to run anywhere without worrying about system differences.

**Do I need Docker?** No. Docker is optional; use any of the run/build methods above, or Docker if you want a containerized deployment.

### Building the Docker Image

Build the Docker image using the multi-stage Dockerfile:

```bash
# Use your repository/binary name as the image tag
docker build -t dnsenumerator:local .
```

**What happens here:** Docker compiles your Go code inside a container and packages it into a minimal runtime image (chainguard/static) that contains nothing but your binary and essential certificates. This creates a secure, small container.

### Running in Docker

Run commands using the Docker image:

```bash
# Display help
docker run --rm dnsenumerator:local help

# Display version
docker run --rm dnsenumerator:local version

# Run subdomain enumeration (the image has no configs/ folder, so pass words inline)
docker run --rm dnsenumerator:local subenum --domain example.com --wordlist "www,mail,api" --wordlistFile ""
```

**Example output:**
```bash
$ docker run --rm dnsenumerator:local subenum --domain example.com --wordlist "www,mail,api" --wordlistFile ""
Enumerating subdomains for example.com
...
Results:
--------
Domain: www.example.com (1)
Parent Domain: example.com | Resolver: 8.8.8.8:53 | Timestamp: 2026-12-11T08:18:14Z (UTC)
  -  A | 172.66.147.243
  -  A | 104.20.23.154
  -  AAAA | 2606:4700:10::6814:179a
  -  AAAA | 2606:4700:10::ac42:93f3
--------------------------------

Statistics:
-----------
Time taken: 378.5028ms
Max Depth: 1
Levels Recursed: 1
Threads used: 1
Words processed: 3
Candidates processed: 3
Hits found: 1
-----------
```

**Note:** The `--rm` flag automatically removes the container after it runs, keeping your system clean.

## Testing and Code Quality

**What is linting?** Linting checks your code for potential bugs, style issues, and best practices. It's like spell-check for code!

### Using godelw verify (Recommended)

The easiest way to verify your code is working correctly:

```bash
./godelw verify
```

**This will:**
- ✅ Check code formatting (is your code styled consistently?)
- ✅ Run linting checks (are there potential bugs or issues?)
- ✅ Run tests (does your code work as expected?)

**Fix any issues it finds before opening a pull request or cutting a release.**

### Running Tests Manually

If you prefer to run tests yourself:

```bash
# Run all tests
go test ./...

# Run tests with coverage (shows which code is tested)
go test -cover ./...
```

**New to testing?** Tests verify that your code works correctly. When you make changes, run tests to make sure you didn't break anything.

### Formatting Your Code

Go has a standard code format. Make your code match it with:

```bash
go fmt ./...
```

**Pro tip:** Most code editors can auto-format on save. This makes your code consistent and easier to read.

### Other Useful Commands

```bash
# Check for common mistakes
go vet ./...

# Run advanced linting (if golangci-lint is installed)
golangci-lint run
```

## Project Structure

```
.
├── cmd/                    # Command implementations
│   ├── root.go            # Root command and CLI setup
│   └── subenum.go         # subenum command implementation
├── internal/              # Internal packages (e.g. subenum logic)
├── vendor/                # Vendored dependencies
├── main.go                # Application entry point
├── go.mod                 # Go module definition
├── go.sum                 # Go module checksums
├── Dockerfile             # Multi-stage Docker build
├── godelw                 # Go development tool wrapper
└── README.md              # This file
```

## Development

Start by reading through the existing code in `cmd/subenum.go` to understand the command pattern, then add new commands following the same structure.

### Quick Start Tips

1. **Start with `go run main.go`** - Test your changes quickly without building
2. **Look at `cmd/subenum.go`** - This shows you the pattern for creating commands
3. **Run `./godelw verify`** - Make sure your code passes all checks before submitting
4. **Ask questions** - If you're stuck or unsure about something, it's better to ask!

### Adding New Commands

To add a new command to the CLI:

1. **Create a new file** in the `cmd/` directory (e.g., `cmd/newcommand.go`)
2. **Copy the pattern** from `cmd/subenum.go` and modify it for your command
3. **Wire it up** in `main.go` by calling your initialization function

**Full Example:**

Create `cmd/greet.go`:
```go
package cmd

import (
    "fmt"
    "github.com/spf13/cobra"
)

// InitGreetCommand adds the greet command to the CLI
func (c *CLI) InitGreetCommand() {
    greetCmd := &cobra.Command{
        Use:   "greet",
        Short: "Print a greeting",
        Long:  "Prints a friendly greeting message",
        Run: func(cmd *cobra.Command, args []string) {
            message, _ := cmd.Flags().GetString("message")
            fmt.Printf("Greeting: %s\n", message)
        },
    }

    // Add a flag
    greetCmd.Flags().String("message", "Hello!", "The message to display")

    // Add the command to the root
    c.RootCmd.AddCommand(greetCmd)
}
```

Then in `main.go`, add after line 17:
```go
cli.InitGreetCommand()
```

**Test it:**
```bash
go run main.go greet --message "Welcome!"
```

### Understanding the Code Structure

```
cmd/
  ├── root.go    - Sets up the CLI and root command
  └── subenum.go - Subdomain enumeration command

main.go          - Entry point, initializes all commands

internal/        - Put your business logic here (not in cmd/)
```

**Best Practice:** Keep `cmd/` files simple - they should only handle CLI input/output. Put complex logic in `internal/` packages.

## Troubleshooting

### go build fails with "cannot find module"

**Problem:** Dependencies aren't properly vendored.

**Solution:**
```bash
go mod tidy
go mod vendor
```

### Docker build fails

**Problem:** Module path might be incorrect, or Docker can't find the files.

**Solution:**
1. Verify `go.mod` has the correct module path
2. Try building locally first: `go build -o dnsenumerator .`
3. If local build works, try Docker again: `docker build -t dnsenumerator:local .`

## License

This project is licensed under the Apache License 2.0 - see the LICENSE file for details.

