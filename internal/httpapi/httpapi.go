// Package httpapi is the JSON API of the service. It turns a request into a
// call on the learning service and the answer into JSON. It holds no rules:
// what is allowed is decided in package learning.
package httpapi

import (
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/shehab20089/patchwork-learning-paths/internal/catalog"
	"github.com/shehab20089/patchwork-learning-paths/internal/coach"
	"github.com/shehab20089/patchwork-learning-paths/internal/learning"
	"github.com/shehab20089/patchwork-learning-paths/internal/skillgraph"
)

// Config lists the parts the API works with. All but FailSwitch are needed.
type Config struct {
	Graph   *skillgraph.Graph
	Catalog *catalog.Catalog
	Service *learning.Service
	Coach   *coach.Coach
	// Log gets one line per request, and the details of every failure.
	Log *slog.Logger
	// FailSwitch, if set, adds a route that makes the next call to the AI
	// model fail. It is for the demo only.
	FailSwitch *coach.Switch
	// Now tells the time. The pace of a learner is counted from today. If
	// it is nil, the clock of the computer is used; a test sets a fixed day.
	Now func() time.Time
}

// API holds what the handlers need. Make one with New.
type API struct {
	graph      *skillgraph.Graph
	catalog    *catalog.Catalog
	service    *learning.Service
	coach      *coach.Coach
	log        *slog.Logger
	failSwitch *coach.Switch
	stages     map[int]string // stage number to stage name
	now        func() time.Time
}

// New returns the API for the parts in cfg.
func New(cfg Config) *API {
	stages := make(map[int]string)
	for _, s := range cfg.Catalog.Stages() {
		stages[s.Number] = s.Name
	}
	now := cfg.Now
	if now == nil {
		now = time.Now
	}
	return &API{
		graph:      cfg.Graph,
		catalog:    cfg.Catalog,
		service:    cfg.Service,
		coach:      cfg.Coach,
		log:        cfg.Log,
		failSwitch: cfg.FailSwitch,
		stages:     stages,
		now:        now,
	}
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
	route("POST /api/goal-templates/compare", a.compareGoals)

	// Skill profile and gap analysis.
	route("GET /api/users/{user}/profile", a.getProfile)
	route("PUT /api/users/{user}/profile", a.putProfile)
	route("POST /api/users/{user}/profile/preview", a.previewProfile)
	route("GET /api/users/{user}/gap", a.getGap)
	route("POST /api/users/{user}/gap", a.draftGap)
	// Start over: forget everything that is saved for this user.
	route("DELETE /api/users/{user}", a.startOver)

	// Learning path.
	route("GET /api/users/{user}/path", a.getPath)
	route("GET /api/users/{user}/path/export", a.exportPath)
	route("PUT /api/users/{user}/path", a.putPath)
	route("POST /api/users/{user}/path/modules", a.addModule)
	route("DELETE /api/users/{user}/path/modules/{skill}", a.removeModule)
	route("PUT /api/users/{user}/path/pace", a.setPace)

	// Progress on one module.
	route("GET /api/users/{user}/path/modules/{skill}", a.getModule)
	route("POST /api/users/{user}/path/modules/{skill}/start", a.startModule)
	route("PUT /api/users/{user}/path/modules/{skill}/checks/{check}", a.setCheck)
	route("PUT /api/users/{user}/path/modules/{skill}/checks/{check}/link", a.setLink)
	route("DELETE /api/users/{user}/path/modules/{skill}/checks/{check}/link", a.removeLink)
	route("POST /api/users/{user}/path/modules/{skill}/done", a.finishModule)

	// AI coach. These always answer: with the model's help, or with rules.
	route("POST /api/users/{user}/path/modules/{skill}/explain", a.explainModule)
	route("POST /api/users/{user}/path/modules/{skill}/resources", a.findResources)
	route("POST /api/users/{user}/coach/suggestion", a.suggest)
	route("POST /api/users/{user}/coach/skills-from-text", a.skillsFromText)
	if a.failSwitch != nil {
		route("POST /api/debug/coach/fail-next", a.failNext)
	}

	// Everything else under /api/ gets a JSON answer too: 405 for a path that
	// exists with other methods, 404 for a path that does not exist.
	route(restOfAPI, func(w http.ResponseWriter, r *http.Request) error {
		if allowed := allowedMethods(mux, r); len(allowed) > 0 {
			list := strings.Join(allowed, ", ")
			w.Header().Set("Allow", list)
			return fmt.Errorf("%w: %s takes %s, not %s", errWrongMethod, r.URL.Path, list, r.Method)
		}
		return notFoundf("there is no %s %s", r.Method, r.URL.Path)
	})

	return a.logRequests(ownPagesOnly(a, mux))
}

// restOfAPI is the pattern that catches every API request no route matches.
const restOfAPI = "/api/"

// allowedMethods returns the methods the path of r has a route for. It asks
// the router, so the list cannot differ from the routes above.
func allowedMethods(mux *http.ServeMux, r *http.Request) []string {
	var allowed []string
	// A copy, so the request of the caller keeps its own method.
	probe := r.Clone(r.Context())
	for _, method := range []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete} {
		probe.Method = method
		if _, pattern := mux.Handler(probe); pattern != restOfAPI {
			allowed = append(allowed, method)
		}
	}
	return allowed
}

// ownPagesOnly refuses a request that changes something when a browser sends
// it for a page of another site.
//
// The API has no login. Without this check, any web page that is open in the
// learner's browser could change their path, or make the coach call the AI
// model, with a hidden form or script. A browser says where a request comes
// from (the Sec-Fetch-Site and Origin headers), and the standard library
// checks that. GET requests pass: they change nothing, and a browser does not
// show the answer to another site. A program that is not a browser, such as
// curl, sends neither header and passes too.
func ownPagesOnly(a *API, next http.Handler) http.Handler {
	protection := http.NewCrossOriginProtection()
	protection.SetDenyHandler(a.handle(func(http.ResponseWriter, *http.Request) error {
		return errCrossOrigin
	}))
	return protection.Handler(next)
}

// healthView is the answer of GET /api/health.
type healthView struct {
	Status string `json:"status"`
	// Demo is true when the route that makes the next AI call fail exists.
	// The screens show their demo button only then.
	Demo bool `json:"demo"`
}

func (a *API) health(w http.ResponseWriter, _ *http.Request) error {
	return writeJSON(w, http.StatusOK, healthView{Status: "ok", Demo: a.failSwitch != nil})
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
