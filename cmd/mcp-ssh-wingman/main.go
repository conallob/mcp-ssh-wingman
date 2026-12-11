package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"os"

	"github.com/conall-obrien/mcp-ssh-wingman/internal/server"
)

var (
	// Build-time variables set by GoReleaser
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// run parses args and runs the server, returning the process exit code.
// It is separate from main so it can be exercised in tests.
func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("mcp-ssh-wingman", flag.ContinueOnError)
	fs.SetOutput(stderr)
	sessionName := fs.String("session", "mcp-wingman", "tmux session name to attach to")
	versionFlag := fs.Bool("version", false, "print version and exit")

	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}

	if *versionFlag {
		fmt.Fprintf(stdout, "mcp-ssh-wingman %s\n", version)
		fmt.Fprintf(stdout, "  commit: %s\n", commit)
		fmt.Fprintf(stdout, "  built:  %s\n", date)
		return 0
	}

	// Log to stderr so it doesn't interfere with JSON-RPC on stdout
	logger := log.New(stderr, "[mcp-ssh-wingman] ", log.Ldate|log.Ltime)
	logger.Printf("Starting MCP server for tmux session: %s", *sessionName)

	srv := server.NewServer(*sessionName, stdin, stdout)
	if err := srv.Start(); err != nil {
		logger.Printf("Server error: %v", err)
		return 1
	}
	return 0
}
