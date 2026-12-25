package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/TheConnMan/tiny-factory-go-smoke/internal/bookmark"
)

type Server struct {
	svc *bookmark.Service
}

func NewServer(svc *bookmark.Service) *Server {
	return &Server{svc: svc}
}

func (s *Server) Router() http.Handler {
	r := chi.NewRouter()
	r.Get("/healthz", s.handleHealth)
	r.Get("/bookmarks", s.handleList)
	r.Post("/bookmarks", s.handleCreate)
	r.Get("/bookmarks/{id}", s.handleGet)
	r.Delete("/bookmarks/{id}", s.handleDelete)
	return r
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleList(w http.ResponseWriter, r *http.Request) {
	bookmarks := s.svc.List()
	q := r.URL.Query().Get("q")
	if q != "" {
		needle := strings.ToLower(q)
		filtered := make([]bookmark.Bookmark, 0, len(bookmarks))
		for _, b := range bookmarks {
			if strings.Contains(strings.ToLower(b.Title), needle) {
				filtered = append(filtered, b)
			}
		}
		bookmarks = filtered
	}
	if values, ok := r.URL.Query()["limit"]; ok {
		raw := ""
		if len(values) > 0 {
			raw = values[0]
		}
		limit, err := strconv.Atoi(raw)
		if err != nil || limit <= 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "limit must be a positive integer"})
			return
		}
		if limit < len(bookmarks) {
			bookmarks = bookmarks[:limit]
		}
	}
	writeJSON(w, http.StatusOK, bookmarks)
}

type createRequest struct {
	Title string `json:"title"`
	URL   string `json:"url"`
}

func (s *Server) handleCreate(w http.ResponseWriter, r *http.Request) {
	var req createRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	b, err := s.svc.Create(req.Title, req.URL)
	if err != nil {
		if errors.Is(err, bookmark.ErrInvalidTitle) || errors.Is(err, bookmark.ErrInvalidURL) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}
	writeJSON(w, http.StatusCreated, b)
}

func (s *Server) handleGet(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	b, err := s.svc.Get(id)
	if err != nil {
		if errors.Is(err, bookmark.ErrNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}
	writeJSON(w, http.StatusOK, b)
}

func (s *Server) handleDelete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := s.svc.Delete(id); err != nil {
		if errors.Is(err, bookmark.ErrNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
