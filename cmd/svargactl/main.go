package main

import (
	"fmt"
	"os"
)

const version = "0.1.0"

func run(args []string, stdout, stderr *os.File) int {
	if len(args) == 0 {
		fmt.Fprintln(stdout, "Svarga Mesh Control CLI")
		fmt.Fprintln(stdout, "Usage: svargactl [version|status]")
		return 0
	}

	switch args[0] {
	case "version":
		fmt.Fprintf(stdout, "svargactl %s\n", version)
		return 0
	case "status":
		fmt.Fprintln(stdout, "Svarga Mesh Core")
		fmt.Fprintln(stdout, "Control plane: not queried (local CLI mode)")
		fmt.Fprintln(stdout, "Consensus: foundational state module")
		fmt.Fprintln(stdout, "WAL: local durable log module")
		return 0
	case "help", "-h", "--help":
		fmt.Fprintln(stdout, "Usage: svargactl [version|status|help]")
		return 0
	default:
		fmt.Fprintf(stderr, "unknown command %q\n", args[0])
		fmt.Fprintln(stderr, "Usage: svargactl [version|status|help]")
		return 2
	}
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
