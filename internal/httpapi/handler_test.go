package httpapi_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/TheConnMan/tiny-factory-go-smoke/internal/bookmark"
	"github.com/TheConnMan/tiny-factory-go-smoke/internal/httpapi"
	"github.com/TheConnMan/tiny-factory-go-smoke/internal/store/memory"
)

func newTestRouter() http.Handler {
	store := memory.NewStore()
	svc := bookmark.NewService(store)
	return httpapi.NewServer(svc).Router()
}

func TestHealthEndpoint(t *testing.T) {
	router := newTestRouter()
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func createBookmark(t *testing.T, router http.Handler, title, rawURL string) {
	t.Helper()
	body := bytes.NewBufferString(`{"title":"` + title + `","url":"` + rawURL + `"}`)
	req := httptest.NewRequest(http.MethodPost, "/bookmarks", body)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
}

func listBookmarks(t *testing.T, router http.Handler, target string) (int, []bookmark.Bookmark) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, target, nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	var items []bookmark.Bookmark
	if err := json.NewDecoder(rec.Body).Decode(&items); err != nil {
		t.Fatalf("decode list failed: %v", err)
	}
	return rec.Code, items
}

func TestListBookmarksFilterCaseInsensitive(t *testing.T) {
	router := newTestRouter()
	createBookmark(t, router, "Docs Home", "https://docs.example.com")
	createBookmark(t, router, "API DOCS", "https://api.example.com")
	createBookmark(t, router, "Blog", "https://blog.example.com")

	code, items := listBookmarks(t, router, "/bookmarks?q=docs")
	if code != http.StatusOK {
		t.Fatalf("expected 200, got %d", code)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 bookmarks, got %d", len(items))
	}
	for _, b := range items {
		if b.Title != "Docs Home" && b.Title != "API DOCS" {
			t.Fatalf("unexpected bookmark title %q", b.Title)
		}
	}
}

func TestListBookmarksNoMatchReturnsEmptyArray(t *testing.T) {
	router := newTestRouter()
	createBookmark(t, router, "Docs Home", "https://docs.example.com")

	req := httptest.NewRequest(http.MethodGet, "/bookmarks?q=nonexistent", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if got := bytes.TrimSpace(rec.Body.Bytes()); string(got) != "[]" {
		t.Fatalf("expected body [], got %q", got)
	}
}

func TestListBookmarksOmittedOrEmptyQReturnsAll(t *testing.T) {
	router := newTestRouter()
	createBookmark(t, router, "Docs Home", "https://docs.example.com")
	createBookmark(t, router, "Blog", "https://blog.example.com")

	for _, target := range []string{"/bookmarks", "/bookmarks?q="} {
		code, items := listBookmarks(t, router, target)
		if code != http.StatusOK {
			t.Fatalf("%s: expected 200, got %d", target, code)
		}
		if len(items) != 2 {
			t.Fatalf("%s: expected 2 bookmarks, got %d", target, len(items))
		}
	}
}

func TestListBookmarksLimit(t *testing.T) {
	router := newTestRouter()
	createBookmark(t, router, "One", "https://one.example.com")
	createBookmark(t, router, "Two", "https://two.example.com")
	createBookmark(t, router, "Three", "https://three.example.com")

	tests := []struct {
		name   string
		target string
		want   int
	}{
		{"smaller than result count", "/bookmarks?limit=2", 2},
		{"equal to result count", "/bookmarks?limit=3", 3},
		{"larger than result count", "/bookmarks?limit=10", 3},
		{"omitted", "/bookmarks", 3},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			code, items := listBookmarks(t, router, tc.target)
			if code != http.StatusOK {
				t.Fatalf("expected 200, got %d", code)
			}
			if len(items) != tc.want {
				t.Fatalf("expected %d bookmarks, got %d", tc.want, len(items))
			}
		})
	}
}

func TestListBookmarksLimitWithQ(t *testing.T) {
	router := newTestRouter()
	createBookmark(t, router, "Docs One", "https://one.example.com")
	createBookmark(t, router, "Docs Two", "https://two.example.com")
	createBookmark(t, router, "Docs Three", "https://three.example.com")
	createBookmark(t, router, "Blog", "https://blog.example.com")

	code, items := listBookmarks(t, router, "/bookmarks?q=docs&limit=2")
	if code != http.StatusOK {
		t.Fatalf("expected 200, got %d", code)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 bookmarks, got %d", len(items))
	}
	for _, b := range items {
		if b.Title != "Docs One" && b.Title != "Docs Two" {
			t.Fatalf("unexpected bookmark title %q", b.Title)
		}
	}

	req := httptest.NewRequest(http.MethodGet, "/bookmarks?q=nonexistent&limit=2", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if got := bytes.TrimSpace(rec.Body.Bytes()); string(got) != "[]" {
		t.Fatalf("expected body [], got %q", got)
	}
}

func TestListBookmarksInvalidLimit(t *testing.T) {
	router := newTestRouter()
	createBookmark(t, router, "One", "https://one.example.com")

	targets := []string{
		"/bookmarks?limit=abc",
		"/bookmarks?limit=0",
		"/bookmarks?limit=-1",
		"/bookmarks?limit=",
	}
	for _, target := range targets {
		t.Run(target, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, target, nil)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("expected 400, got %d: %s", rec.Code, rec.Body.String())
			}
			var payload map[string]string
			if err := json.NewDecoder(rec.Body).Decode(&payload); err != nil {
				t.Fatalf("decode error failed: %v", err)
			}
			if payload["error"] == "" {
				t.Fatalf("expected error message, got %v", payload)
			}
		})
	}
}

func TestBookmarkCRUDLifecycle(t *testing.T) {
	router := newTestRouter()

	body := bytes.NewBufferString(`{"title":"Example","url":"https://example.com"}`)
	createReq := httptest.NewRequest(http.MethodPost, "/bookmarks", body)
	createRec := httptest.NewRecorder()
	router.ServeHTTP(createRec, createReq)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", createRec.Code, createRec.Body.String())
	}

	var created bookmark.Bookmark
	if err := json.NewDecoder(createRec.Body).Decode(&created); err != nil {
		t.Fatalf("decode failed: %v", err)
	}

	getReq := httptest.NewRequest(http.MethodGet, "/bookmarks/"+created.ID, nil)
	getRec := httptest.NewRecorder()
	router.ServeHTTP(getRec, getReq)
	if getRec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", getRec.Code)
	}

	listReq := httptest.NewRequest(http.MethodGet, "/bookmarks", nil)
	listRec := httptest.NewRecorder()
	router.ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", listRec.Code)
	}
	var items []bookmark.Bookmark
	if err := json.NewDecoder(listRec.Body).Decode(&items); err != nil {
		t.Fatalf("decode list failed: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 bookmark, got %d", len(items))
	}

	delReq := httptest.NewRequest(http.MethodDelete, "/bookmarks/"+created.ID, nil)
	delRec := httptest.NewRecorder()
	router.ServeHTTP(delRec, delReq)
	if delRec.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", delRec.Code)
	}

	missingReq := httptest.NewRequest(http.MethodGet, "/bookmarks/"+created.ID, nil)
	missingRec := httptest.NewRecorder()
	router.ServeHTTP(missingRec, missingReq)
	if missingRec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", missingRec.Code)
	}
}
