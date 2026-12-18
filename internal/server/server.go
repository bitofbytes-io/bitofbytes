// Package server builds the site's HTTP handler: routes, static file serving,
// and the middleware chain.
package server

import (
	"log/slog"
	"net/http"
	"path/filepath"

	"github.com/DryWaters/bitofbytes/controllers"
	"github.com/DryWaters/bitofbytes/controllers/middleware"
	"github.com/DryWaters/bitofbytes/internal/config"
	"github.com/DryWaters/bitofbytes/internal/metrics"
	"github.com/DryWaters/bitofbytes/internal/status"
	"github.com/DryWaters/bitofbytes/models"
	"github.com/DryWaters/bitofbytes/templates"
	"github.com/DryWaters/bitofbytes/views"
)

// Site serves the portfolio and exposes its poller to the process lifecycle.
type Site struct {
	http.Handler
	Status *status.Checker
}

// New loads one catalogue for the site and its status checks. An empty
// assetVersion keeps development CSS and JavaScript URLs unversioned.
func New(cfg config.Config, logger *slog.Logger, m *metrics.Metrics, staticDir, assetVersion string) *Site {
	page := func(name string) views.Page {
		return views.Must(views.ParseFS(assetVersion, templates.FS, name, "base.gohtml"))
	}
	projects := models.Projects()
	projectStatus := status.New(projects)
	portfolio := controllers.NewPortfolio(projects, controllers.PortfolioTemplates{
		Home:          page("home/index.gohtml"),
		ProjectsIndex: page("projects/index.gohtml"),
		ProjectDetail: page("projects/detail.gohtml"),
		UpdatesIndex:  page("updates/index.gohtml"),
		NotFound:      page("errors/404.gohtml"),
	})

	r := http.NewServeMux()
	r.HandleFunc("GET /{$}", portfolio.Home)
	r.HandleFunc("GET /projects", portfolio.ProjectsIndex)
	r.HandleFunc("GET /projects/{slug}", portfolio.ProjectDetail)
	r.HandleFunc("GET /projects/{slug}/feed.xml", portfolio.ProjectFeed)
	r.HandleFunc("GET /updates", portfolio.UpdatesIndex)
	r.Handle("GET /status", controllers.Status{Snapshot: projectStatus.Snapshot, Page: page("status/index.gohtml")})
	r.HandleFunc("GET /feed.xml", portfolio.Feed)
	// /health means the process is up and /ready means its dependencies are.
	// bob has no database or mount, so /ready has nothing to check and always
	// reports ok. /healthz stays for the image's HEALTHCHECK.
	r.HandleFunc("GET /health", health)
	r.HandleFunc("GET /healthz", health)
	r.HandleFunc("GET /ready", ready)
	r.HandleFunc("GET /sitemap.xml", portfolio.Sitemap)

	alias := func(path, name string) {
		r.Handle("GET "+path, cacheStatic(assetVersion, serveStaticFile(staticDir, name)))
	}
	alias("/robots.txt", "robots.txt")
	alias("/favicon.ico", "favicon.ico")
	alias("/apple-touch-icon.png", "apple-touch-icon.png")
	alias("/apple-touch-icon-precomposed.png", "apple-touch-icon.png")

	staticHandler := http.FileServer(noDirFS{http.Dir(staticDir)})
	r.Handle("GET /static/", cacheStatic(assetVersion, http.StripPrefix("/static/", staticHandler)))
	// Catch-all for paths no route above matches: the branded 404 page.
	r.HandleFunc("GET /", portfolio.NotFound)

	handler := middleware.SecureHeaders(cfg.EnableHSTS)(r)
	// Keep request timing outermost so it covers every middleware.
	return &Site{Handler: middleware.RequestLogger(logger, m.Observe)(handler), Status: projectStatus}
}

func health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}

func ready(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

func serveStaticFile(staticDir string, name string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, filepath.Join(staticDir, name))
	}
}
