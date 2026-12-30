// Command showcase serves every ruta component on one page, for visual review
// in light and dark themes, both brand schemes and every locale.
//
//	go run ./cmd/showcase            # http://localhost:7331
//	go run ./cmd/showcase -addr :8080
package main

import (
	"context"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"slices"
	"time"

	"github.com/a-h/templ"

	"github.com/infoma-tech/ruta"
)

const (
	maxBody   = 64 << 10
	maxSearch = 100
)

func oneOf(value string, allowed ...string) string {
	if slices.Contains(allowed, value) {
		return value
	}
	return ""
}

func truncate(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

func frame(r *http.Request) (pageVM, context.Context) {
	q := r.URL.Query()
	loc := ruta.English
	if q.Get("lang") == "uk" {
		loc = ruta.Ukrainian
	}
	vm := pageVM{
		Lang:   loc.Lang,
		Brand:  oneOf(q.Get("brand"), "smereka"),
		Tab:    oneOf(q.Get("tab"), "list", "archive"),
		Search: truncate(q.Get("q"), maxSearch),
	}
	return vm, ruta.WithLocale(r.Context(), loc)
}

func main() {
	addr := flag.String("addr", "localhost:7331", "listen address")
	flag.Parse()

	mux := http.NewServeMux()
	mux.Handle(ruta.AssetPrefix, http.StripPrefix(ruta.AssetPrefix, ruta.Assets()))
	mux.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	mux.HandleFunc("POST /action", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		vm := pageVM{Lang: oneOf(q.Get("lang"), "uk"), Brand: oneOf(q.Get("brand"), "smereka"), Tab: oneOf(q.Get("tab"), "list", "archive")}
		http.Redirect(w, r, vm.link("", "")+"done=1#overlays", http.StatusSeeOther)
	})
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		vm, ctx := frame(r)
		vm.Done = r.URL.Query().Get("done") == "1"
		vm.Query = vm.link("", "")[2:]
		templ.Handler(page(vm)).ServeHTTP(w, r.WithContext(ctx))
	})

	mux.HandleFunc("GET /requests", func(w http.ResponseWriter, r *http.Request) {
		vm, ctx := frame(r)
		vm.Open = oneOf(r.URL.Query().Get("open"), "1", "2", "3")
		templ.Handler(requestsPage(vm)).ServeHTTP(w, r.WithContext(ctx))
	})
	mux.HandleFunc("GET /sign-in", func(w http.ResponseWriter, r *http.Request) {
		vm, ctx := frame(r)
		templ.Handler(signInPage(vm)).ServeHTTP(w, r.WithContext(ctx))
	})

	srv := &http.Server{
		Addr:              *addr,
		Handler:           http.MaxBytesHandler(mux, maxBody),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 << 10,
	}
	slog.Info("showcase", "url", "http://"+*addr)
	if err := srv.ListenAndServe(); err != nil {
		slog.Error("serve", "error", err)
		os.Exit(1)
	}
}
