package web

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

func TestHandlerAppURLs(t *testing.T) {
	handler, err := Handler()
	if err != nil {
		t.Fatal(err)
	}
	root := httptest.NewRecorder()
	handler.ServeHTTP(root, httptest.NewRequest(http.MethodGet, "/", nil))
	if root.Code != http.StatusOK {
		t.Fatalf("root status = %d", root.Code)
	}
	for _, path := range []string{"/gta-live", "/gta-live/"} {
		t.Run(path, func(t *testing.T) {
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
			if response.Code != http.StatusOK || response.Body.String() != root.Body.String() {
				t.Fatalf("app URL did not serve the root frontend: status = %d", response.Code)
			}
		})
	}
	asset := regexp.MustCompile(`src="(/assets/[^"]+)"`).FindStringSubmatch(root.Body.String())
	if len(asset) != 2 {
		t.Fatal("frontend has no absolute asset URL")
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, asset[1], nil))
	if response.Code != http.StatusOK || strings.Contains(response.Header().Get("Content-Type"), "text/html") {
		t.Fatalf("frontend asset status = %d, content type = %q", response.Code, response.Header().Get("Content-Type"))
	}
	missing := httptest.NewRecorder()
	handler.ServeHTTP(missing, httptest.NewRequest(http.MethodGet, "/missing-page", nil))
	if missing.Code != http.StatusNotFound {
		t.Fatalf("missing page status = %d, want 404", missing.Code)
	}
}
