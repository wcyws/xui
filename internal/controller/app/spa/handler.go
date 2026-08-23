// Package spa serves the Controller's compile-time embedded production SPA.
package spa

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"time"
)

// The PM16 build output is staged here before the Controller executable is
// built. The tracked marker keeps a fresh checkout compilable; NewHandler
// still fails when the real index.html has not been staged.
//
//go:embed all:dist/**
var embeddedDist embed.FS

// NewHandler returns the real embedded SPA handler. It fails closed when the
// production build has not staged index.html.
func NewHandler() (http.Handler, error) {
	assets, err := fs.Sub(embeddedDist, "dist")
	if err != nil {
		return nil, fmt.Errorf("open embedded SPA staging: %w", err)
	}
	return newHandler(assets)
}

func newHandler(assets fs.FS) (http.Handler, error) {
	index, err := fs.Stat(assets, "index.html")
	if err != nil {
		return nil, fmt.Errorf("embedded SPA index.html is missing: %w", err)
	}
	if index.IsDir() {
		return nil, errors.New("embedded SPA index.html is a directory")
	}
	indexContent, err := fs.ReadFile(assets, "index.html")
	if err != nil {
		return nil, fmt.Errorf("read embedded SPA index.html: %w", err)
	}
	return &handler{
		assets:     assets,
		fileServer: http.FileServer(http.FS(assets)),
		index:      indexContent,
		indexTime:  index.ModTime(),
	}, nil
}

type handler struct {
	assets     fs.FS
	fileServer http.Handler
	index      []byte
	indexTime  time.Time
}

func (h *handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if isAPIRoute(r.URL.Path) {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.NotFound(w, r)
		return
	}

	requestPath := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
	if requestPath != "." && requestPath != "" {
		if requestPath == "index.html" {
			h.serveIndex(w, r)
			return
		}
		if file, err := fs.Stat(h.assets, requestPath); err == nil && !file.IsDir() {
			h.fileServer.ServeHTTP(w, r)
			return
		}
		if path.Ext(requestPath) != "" {
			http.NotFound(w, r)
			return
		}
	}

	h.serveIndex(w, r)
}

func (h *handler) serveIndex(w http.ResponseWriter, r *http.Request) {
	http.ServeContent(w, r, "index.html", h.indexTime, bytes.NewReader(h.index))
}

func isAPIRoute(requestPath string) bool {
	return requestPath == "/api/v1" || strings.HasPrefix(requestPath, "/api/v1/")
}
