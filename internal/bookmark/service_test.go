package bookmark_test

import (
	"errors"
	"testing"

	"github.com/TheConnMan/tiny-factory-go-smoke/internal/bookmark"
	"github.com/TheConnMan/tiny-factory-go-smoke/internal/store/memory"
)

func TestServiceCreateGetDelete(t *testing.T) {
	svc := bookmark.NewService(memory.NewStore())

	created, err := svc.Create("Go Docs", "https://go.dev/doc/")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if created.ID == "" {
		t.Fatal("expected non-empty ID")
	}

	got, err := svc.Get(created.ID)
	if err != nil {
		t.Fatalf("get failed: %v", err)
	}
	if got.Title != "Go Docs" || got.URL != "https://go.dev/doc/" {
		t.Fatalf("unexpected bookmark: %+v", got)
	}

	list := svc.List()
	if len(list) != 1 {
		t.Fatalf("expected 1 bookmark, got %d", len(list))
	}

	if err := svc.Delete(created.ID); err != nil {
		t.Fatalf("delete failed: %v", err)
	}
	if _, err := svc.Get(created.ID); !errors.Is(err, bookmark.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestServiceCreateValidation(t *testing.T) {
	svc := bookmark.NewService(memory.NewStore())

	if _, err := svc.Create("", "https://example.com"); !errors.Is(err, bookmark.ErrInvalidTitle) {
		t.Fatalf("expected ErrInvalidTitle, got %v", err)
	}
	if _, err := svc.Create("   ", "https://example.com"); !errors.Is(err, bookmark.ErrInvalidTitle) {
		t.Fatalf("expected ErrInvalidTitle for whitespace-only title, got %v", err)
	}
	if _, err := svc.Create("Bad URL", "not-a-url"); !errors.Is(err, bookmark.ErrInvalidURL) {
		t.Fatalf("expected ErrInvalidURL, got %v", err)
	}
	if _, err := svc.Create("Missing Scheme", "example.com"); !errors.Is(err, bookmark.ErrInvalidURL) {
		t.Fatalf("expected ErrInvalidURL for missing scheme, got %v", err)
	}
	if _, err := svc.Create("FTP", "ftp://example.com/file"); !errors.Is(err, bookmark.ErrInvalidURL) {
		t.Fatalf("expected ErrInvalidURL for ftp scheme, got %v", err)
	}
	if _, err := svc.Create("Scheme Only", "https://"); !errors.Is(err, bookmark.ErrInvalidURL) {
		t.Fatalf("expected ErrInvalidURL for missing host, got %v", err)
	}
	if _, err := svc.Create("HTTP", "http://example.com"); err != nil {
		t.Fatalf("expected http URL to be accepted, got %v", err)
	}
}

func TestServiceCreateTrimsWhitespace(t *testing.T) {
	svc := bookmark.NewService(memory.NewStore())

	created, err := svc.Create("  Go Docs \t", "  https://go.dev/doc/  ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if created.Title != "Go Docs" {
		t.Fatalf("expected trimmed title, got %q", created.Title)
	}
	if created.URL != "https://go.dev/doc/" {
		t.Fatalf("expected trimmed URL, got %q", created.URL)
	}

	got, err := svc.Get(created.ID)
	if err != nil {
		t.Fatalf("get failed: %v", err)
	}
	if got.Title != "Go Docs" {
		t.Fatalf("expected trimmed persisted title, got %q", got.Title)
	}
	if got.URL != "https://go.dev/doc/" {
		t.Fatalf("expected trimmed persisted URL, got %q", got.URL)
	}
}
