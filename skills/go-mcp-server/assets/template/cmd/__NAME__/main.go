// Command __NAME__ is an MCP server (stdio) for __DESC__.
//
// Environment:
//
//	__ENV___TOKEN      API token, with or without "Bearer " (required)
//	__ENV___API_BASE   API base URL (default api.DefaultBaseURL)
//	__ENV___READ_ONLY  "1" to skip the tools that change data
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"runtime"
	"syscall"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"__MODULE__/internal/api"
	"__MODULE__/internal/tools"
)

// Build information, set at build time with -ldflags "-X main.version=…" (see Makefile).
var (
	version = "dev"
	commit  = "unknown"
	date    = "unknown"
)

// buildInfo describes the binary, e.g. "0.1.0 (commit dffba0e, built 2026-12-03T16:00:00Z, linux/amd64)".
func buildInfo() string {
	return fmt.Sprintf("%s (commit %s, built %s, %s/%s)", version, commit, date, runtime.GOOS, runtime.GOARCH)
}

func main() {
	log.SetFlags(0)
	log.SetOutput(os.Stderr) // stdout carries JSON-RPC: never print to it

	if len(os.Args) > 1 && (os.Args[1] == "--version" || os.Args[1] == "-v") {
		fmt.Println("__NAME__", buildInfo())
		return
	}
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	token := os.Getenv("__ENV___TOKEN")
	if token == "" {
		return errors.New("missing __ENV___TOKEN environment variable")
	}
	client, err := api.New(token, os.Getenv("__ENV___API_BASE"))
	if err != nil {
		return err
	}
	log.Printf("__NAME__ %s", buildInfo())

	server := mcp.NewServer(&mcp.Implementation{Name: "__SERVER__", Version: version}, nil)
	tools.Register(server, client, tools.Options{
		ReadOnly:  os.Getenv("__ENV___READ_ONLY") == "1",
		BuildInfo: buildInfo(),
	})

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return server.Run(ctx, &mcp.StdioTransport{})
}
