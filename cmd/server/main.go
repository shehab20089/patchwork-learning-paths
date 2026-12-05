// Command server runs the learning-path service: the JSON API on top of the
// rules, with the data in a SQLite file and an AI coach that asks Claude. It
// also serves the screens, once they are built.
//
// This file only starts things: it reads the settings, connects the parts,
// serves, and shuts down cleanly. The rules are in internal/learning.
//
// The key for Claude is not a setting of this program. The Claude client
// finds it itself: the ANTHROPIC_API_KEY environment variable, or the
// sign-in made with "ant auth login". Without one the service still works:
// the coach then answers with rules.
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
	"github.com/shehab20089/patchwork-learning-paths/internal/coach"
	"github.com/shehab20089/patchwork-learning-paths/internal/httpapi"
	"github.com/shehab20089/patchwork-learning-paths/internal/learning"
	"github.com/shehab20089/patchwork-learning-paths/internal/skillgraph"
	"github.com/shehab20089/patchwork-learning-paths/internal/sqlite"
	"github.com/shehab20089/patchwork-learning-paths/internal/webui"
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
	coachModel := flags.String("coach-model", "claude-opus-5-5", `Claude model the AI coach asks, or "off" to run without AI`)
	coachTimeout := flags.Duration("coach-timeout", 20*time.Second, "time limit for one answer of the AI coach (finding resources takes two steps, each with this limit)")
	demo := flags.Bool("demo", false, "add POST /api/debug/coach/fail-next, which makes the next AI call fail")
	webDir := flags.String("web", "web/dist", "folder of the built screens (made by \"npm run build\" in web)")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil // -h printed the usage: that is not a failure
		}
		return err
	}
	if *coachModel == "" {
		return errors.New(`-coach-model is empty: give a model id, or "off"`)
	}
	if *coachTimeout <= 0 {
		return fmt.Errorf("-coach-timeout is %s: it must be more than zero", *coachTimeout)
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

	api := httpapi.Config{
		Graph:   graph,
		Catalog: content,
		Service: learning.NewService(learning.NewPlanner(graph, content), store),
		Log:     log,
	}
	api.Coach, api.FailSwitch = newCoach(*coachModel, *coachTimeout, *demo, graph, log)

	// The API answers under /api/. Every other address belongs to the screens.
	screens := os.DirFS(*webDir)
	hasScreens := webui.Built(screens)
	mux := http.NewServeMux()
	mux.Handle("/api/", httpapi.New(api).Handler())
	if hasScreens {
		mux.Handle("/", webui.Handler(screens))
	} else {
		mux.Handle("/", webui.NotBuilt(*webDir))
	}

	server := &http.Server{
		Handler: mux,
		// Time limits, so a slow or stuck caller cannot hold a connection
		// open for ever.
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		// An answer may wait for the coach, so it gets more time than the
		// coach does. Finding resources takes two steps (a web search, then a
		// pick), and each has the coach's time limit.
		WriteTimeout: 2**coachTimeout + 10*time.Second,
		IdleTimeout:  2 * time.Minute,
	}

	listener, err := net.Listen("tcp", *addr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", *addr, err)
	}
	log.Info("listening", "url", "http://"+listener.Addr().String(),
		"skills", graph.Len(), "db", *dbPath, "coach", *coachModel, "demo", api.FailSwitch != nil,
		"screens", hasScreens)
	if !hasScreens {
		log.Warn("the screens are not built: only the API is served", "web", *webDir)
	}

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

// newCoach returns the AI coach. For a demo it also returns the switch that
// makes the next call to the model fail; otherwise the switch is nil.
func newCoach(modelID string, timeout time.Duration, demo bool, g *skillgraph.Graph, log *slog.Logger) (*coach.Coach, *coach.Switch) {
	if modelID == "off" {
		// No model: there is nothing to make fail either.
		return coach.New(nil, g, timeout, log), nil
	}

	// The coach only knows the Model interface, so the real model can be
	// wrapped without the coach noticing.
	var model coach.Model = coach.NewClaude(modelID)
	var failSwitch *coach.Switch
	if demo {
		failSwitch = coach.NewSwitch(model)
		model = failSwitch
	}
	return coach.New(model, g, timeout, log), failSwitch
}
