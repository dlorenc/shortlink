package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func shorten(t *testing.T, h http.Handler, link string) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(link)))
	return w
}

func follow(h http.Handler, code string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/"+code, nil))
	return w
}

func TestShortenAndFollow(t *testing.T) {
	h := Handler(NewMemoryStore())
	w := shorten(t, h, "https://example.com/a")
	if w.Code != http.StatusCreated {
		t.Fatalf("shorten: got %d, want %d", w.Code, http.StatusCreated)
	}
	got := follow(h, strings.TrimSpace(w.Body.String()))
	if got.Code != http.StatusFound || got.Header().Get("Location") != "https://example.com/a" {
		t.Fatalf("follow: got %d to %q", got.Code, got.Header().Get("Location"))
	}
}

func TestRejectsBadURLs(t *testing.T) {
	h := Handler(NewMemoryStore())
	for _, link := range []string{"", "nope", "ftp://example.com", "https://"} {
		if w := shorten(t, h, link); w.Code != http.StatusBadRequest {
			t.Errorf("shorten %q: got %d, want %d", link, w.Code, http.StatusBadRequest)
		}
	}
}

func TestUnknownCode(t *testing.T) {
	if w := follow(Handler(NewMemoryStore()), "missing"); w.Code != http.StatusNotFound {
		t.Errorf("got %d, want %d", w.Code, http.StatusNotFound)
	}
}

func TestConcurrentUse(t *testing.T) {
	h := Handler(NewMemoryStore())
	var wg sync.WaitGroup
	for i := range 50 {
		wg.Go(func() {
			w := shorten(t, h, fmt.Sprintf("https://example.com/%d", i))
			if got := follow(h, strings.TrimSpace(w.Body.String())); got.Code != http.StatusFound {
				t.Errorf("link %d: got %d, want %d", i, got.Code, http.StatusFound)
			}
		})
	}
	wg.Wait()
}
