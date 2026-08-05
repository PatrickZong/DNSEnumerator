package main

import (
	"flag"
	"os"

	"github.com/PatrickZong/DNSEnumerator/cmd"
)

var version = "none"

func main() {
	flag.Parse()

	cli := cmd.NewCLI(version)
	cli.InitRootCommand()
	cli.InitHelloCommand()
	cli.InitDNSEnumCommand()

	if err := cli.RootCmd.Execute(); err != nil {
		os.Exit(1)
	}

	os.Exit(0)
}
