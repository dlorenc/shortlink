// Command shortlink is a small URL shortener.
package main

import (
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/davidbyttow/govips/v2/vips"
)

// Code returns the short code for a URL.
func Code(link string) string {
	sum := sha256.Sum256([]byte(link))
	return base64.RawURLEncoding.EncodeToString(sum[:])[:7]
}

// Handler serves POST / to shorten a URL and GET /CODE to follow one.
func Handler(store Store) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /{$}", func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 2048))
		if err != nil {
			http.Error(w, "too long", http.StatusRequestEntityTooLarge)
			return
		}
		link := strings.TrimSpace(string(body))
		if u, err := url.Parse(link); err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
			http.Error(w, "not a URL", http.StatusBadRequest)
			return
		}
		code := Code(link)
		if err := store.Put(r.Context(), code, link); err != nil {
			http.Error(w, "could not save", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, code+"\n")
	})
	mux.HandleFunc("GET /{code}", func(w http.ResponseWriter, r *http.Request) {
		link, err := store.Get(r.Context(), r.PathValue("code"))
		switch {
		case errors.Is(err, ErrNotFound):
			http.NotFound(w, r)
		case err != nil:
			http.Error(w, "could not load", http.StatusInternalServerError)
		default:
			http.Redirect(w, r, link, http.StatusFound)
		}
	})
	mux.HandleFunc("POST /preview", servePreview)
	return mux
}

func main() {
	var store Store = NewMemoryStore()
	if addr := os.Getenv("REDIS_ADDR"); addr != "" {
		store = NewRedisStore(addr)
	}
	if path := os.Getenv("SQLITE_PATH"); path != "" {
		db, err := NewSQLiteStore(path)
		if err != nil {
			log.Fatal(err)
		}
		store = db
	}
	if err := vips.Startup(nil); err != nil {
		log.Fatal(err)
	}
	server := &http.Server{Addr: ":8080", Handler: Handler(store), ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(server.ListenAndServe())
}
