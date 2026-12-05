// Package webui serves the screens: the React app that "npm run build"
// writes to web/dist. It holds no rules. The screens get everything they
// show from the JSON API.
package webui

import (
	"fmt"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

// index is the one HTML page of the app. Every screen starts from it.
const index = "index.html"

// Built reports whether files holds a built app.
func Built(files fs.FS) bool {
	return isFile(files, index)
}

// Handler serves the app in files.
//
// The app has one HTML page and draws its screens in the browser, so an
// address such as /profile is not a file on disk. Such an address gets the
// page, and the app then shows the right screen. An address that looks like
// a file (it has an extension) and is missing gets a 404, so a wrong link to
// a script does not come back as HTML.
func Handler(files fs.FS) http.Handler {
	static := http.FileServerFS(files)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !isRead(w, r) {
			return
		}
		name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		switch {
		case isFile(files, name):
			static.ServeHTTP(w, r)
		case path.Ext(name) != "":
			http.NotFound(w, r)
		default:
			// The page names the script files of the current build, so the
			// browser must ask for it again every time.
			w.Header().Set("Cache-Control", "no-cache")
			http.ServeFileFS(w, r, files, index)
		}
	})
}

// NotBuilt answers every address with a short text that says how to build
// the screens. dir is the folder the server looked in.
func NotBuilt(dir string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !isRead(w, r) {
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprintf(w, "The screens are not built: there is no %s in %q.\n\n"+
			"Run \"npm ci\" and \"npm run build\" in the folder web, then start the server again.\n"+
			"The API works without the screens: try /api/health.\n", index, dir)
	})
}

// isRead reports whether r only reads. If not, it answers 405.
func isRead(w http.ResponseWriter, r *http.Request) bool {
	if r.Method == http.MethodGet || r.Method == http.MethodHead {
		return true
	}
	w.Header().Set("Allow", "GET, HEAD")
	http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	return false
}

// isFile reports whether name is a file in files. A folder is not a file, so
// the content of a folder is never listed.
func isFile(files fs.FS, name string) bool {
	info, err := fs.Stat(files, name)
	return err == nil && !info.IsDir()
}
