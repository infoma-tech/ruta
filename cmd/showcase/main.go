// Command showcase serves every ruta component on one page, for visual review
// in light and dark themes, both brand schemes and every locale.
//
//	go run ./cmd/showcase            # http://localhost:7331
//	go run ./cmd/showcase -addr :8080
package main

import (
	"flag"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/a-h/templ"

	"github.com/infoma-tech/ruta"
)

func main() {
	addr := flag.String("addr", "localhost:7331", "listen address")
	flag.Parse()

	mux := http.NewServeMux()
	mux.Handle(ruta.AssetPrefix, http.StripPrefix(ruta.AssetPrefix, ruta.Assets()))
	mux.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	mux.HandleFunc("POST /action", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/?"+r.URL.RawQuery+"&done=1#overlays", http.StatusSeeOther)
	})
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		loc := ruta.English
		if q.Get("lang") == "uk" {
			loc = ruta.Ukrainian
		}
		ctx := ruta.WithLocale(r.Context(), loc)
		vm := pageVM{Lang: loc.Lang, Brand: q.Get("brand"), Done: q.Get("done") == "1", Query: r.URL.RawQuery, Tab: q.Get("tab"), Search: q.Get("q")}
		templ.Handler(page(vm)).ServeHTTP(w, r.WithContext(ctx))
	})

	srv := &http.Server{Addr: *addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	slog.Info("showcase", "url", "http://"+*addr)
	if err := srv.ListenAndServe(); err != nil {
		slog.Error("serve", "error", err)
		os.Exit(1)
	}
}
