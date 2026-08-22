package web

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"

	"github.com/lacsar712/cryovac/internal/api"
)

//go:embed static/*
var staticFS embed.FS

func Handler(apiServer *api.Server) (http.Handler, error) {
	sub, err := fs.Sub(staticFS, "static")
	if err != nil {
		return nil, err
	}
	static := http.FileServer(http.FS(sub))
	apiHandler := apiServer.Handler()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/health" || strings.HasPrefix(r.URL.Path, "/api/") {
			apiHandler.ServeHTTP(w, r)
			return
		}
		static.ServeHTTP(w, r)
	}), nil
}
