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
