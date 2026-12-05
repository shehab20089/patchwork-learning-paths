// Command server runs the learning-path service: the JSON API on top of the
// rules, with the data in a SQLite file.
//
// This file only starts things: it reads the settings, connects the parts,
// serves, and shuts down cleanly. The rules are in internal/learning.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/shehab20089/patchwork-learning-paths/internal/catalog"
	"github.com/shehab20089/patchwork-learning-paths/internal/httpapi"
	"github.com/shehab20089/patchwork-learning-paths/internal/learning"
	"github.com/shehab20089/patchwork-learning-paths/internal/skillgraph"
	"github.com/shehab20089/patchwork-learning-paths/internal/sqlite"
)

func main() {
	if err := run(context.Background(), os.Args[1:], os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "server:", err)
		os.Exit(1)
	}
}

// run starts the server and returns when ctx is cancelled, when the program
// is asked to stop (Ctrl+C), or when something fails. main only calls run,
// so a test can start the whole program the same way.
func run(ctx context.Context, args []string, logs io.Writer) error {
	flags := flag.NewFlagSet("server", flag.ContinueOnError)
	flags.SetOutput(logs)
	addr := flags.String("addr", "localhost:8080", "address to listen on")
	dbPath := flags.String("db", "patchwork.db", "path of the SQLite database file (created if missing)")
	skillsPath := flags.String("skills", "skills.json", "path of the skill graph file")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil // -h printed the usage: that is not a failure
		}
		return err
	}

	// ctx is cancelled on Ctrl+C or when the system asks the program to stop.
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	log := slog.New(slog.NewTextHandler(logs, nil))

	graph, err := skillgraph.Load(*skillsPath)
	if err != nil {
		return err
	}
	content, err := catalog.Default(graph)
	if err != nil {
		return err
	}
	store, err := sqlite.Open(ctx, *dbPath)
	if err != nil {
		return err
	}
	defer store.Close()

	service := learning.NewService(learning.NewPlanner(graph, content), store)
	server := &http.Server{
		Handler: httpapi.New(graph, content, service, log).Handler(),
		// Time limits, so a slow or stuck caller cannot hold a connection
		// open for ever.
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}

	listener, err := net.Listen("tcp", *addr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", *addr, err)
	}
	log.Info("listening", "url", "http://"+listener.Addr().String(), "skills", graph.Len(), "db", *dbPath)

	// Serve blocks, so it runs in its own goroutine and reports back through
	// the channel. The select below waits for whichever comes first.
	served := make(chan error, 1)
	go func() { served <- server.Serve(listener) }()

	select {
	case err := <-served:
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}

	// Stop taking new requests and give the running ones a moment to end.
	log.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shut down: %w", err)
	}
	return nil
}
