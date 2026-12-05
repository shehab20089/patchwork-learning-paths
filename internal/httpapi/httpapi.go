// Package httpapi is the JSON API of the service. It turns a request into a
// call on the learning service and the answer into JSON. It holds no rules:
// what is allowed is decided in package learning.
package httpapi

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/shehab20089/patchwork-learning-paths/internal/catalog"
	"github.com/shehab20089/patchwork-learning-paths/internal/learning"
	"github.com/shehab20089/patchwork-learning-paths/internal/skillgraph"
)

// API holds what the handlers need. Make one with New.
type API struct {
	graph   *skillgraph.Graph
	catalog *catalog.Catalog
	service *learning.Service
	log     *slog.Logger
	stages  map[int]string // stage number to stage name
}

// New returns the API for a skill graph, a catalog and a learning service.
// Requests and failures are written to log.
func New(g *skillgraph.Graph, c *catalog.Catalog, service *learning.Service, log *slog.Logger) *API {
	stages := make(map[int]string)
	for _, s := range c.Stages() {
		stages[s.Number] = s.Name
	}
	return &API{graph: g, catalog: c, service: service, log: log, stages: stages}
}

// Handler returns the routes of the API.
//
// The standard router matches the method and the path, and gives the parts
// in braces to the handler through r.PathValue.
func (a *API) Handler() http.Handler {
	mux := http.NewServeMux()
	route := func(pattern string, h handlerFunc) {
		mux.Handle(pattern, a.handle(h))
	}

	route("GET /api/health", a.health)

	// The skill graph and the catalog: the same for everyone.
	route("GET /api/skills", a.listSkills)
	route("GET /api/goal-templates", a.listGoalTemplates)

	// Skill profile and gap analysis.
	route("GET /api/users/{user}/profile", a.getProfile)
	route("PUT /api/users/{user}/profile", a.putProfile)
	route("POST /api/users/{user}/profile/preview", a.previewProfile)
	route("GET /api/users/{user}/gap", a.getGap)
	route("POST /api/users/{user}/gap", a.draftGap)

	// Learning path.
	route("GET /api/users/{user}/path", a.getPath)
	route("PUT /api/users/{user}/path", a.putPath)
	route("POST /api/users/{user}/path/modules", a.addModule)
	route("DELETE /api/users/{user}/path/modules/{skill}", a.removeModule)

	// Progress on one module.
	route("GET /api/users/{user}/path/modules/{skill}", a.getModule)
	route("POST /api/users/{user}/path/modules/{skill}/start", a.startModule)
	route("PUT /api/users/{user}/path/modules/{skill}/checks/{check}", a.setCheck)
	route("POST /api/users/{user}/path/modules/{skill}/done", a.finishModule)

	// Everything else under /api/ gets a JSON answer too.
	route("/api/", func(_ http.ResponseWriter, r *http.Request) error {
		return notFoundf("there is no %s %s", r.Method, r.URL.Path)
	})

	return a.logRequests(mux)
}

func (a *API) health(w http.ResponseWriter, _ *http.Request) error {
	return writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// logRequests writes one log line per request. It never logs a body.
func (a *API) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		a.log.InfoContext(r.Context(), "request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"duration", time.Since(start),
		)
	})
}

// statusRecorder remembers the status code a handler sends, for the log.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

// Unwrap lets http.ResponseController reach the real writer.
func (r *statusRecorder) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}
