package memory_test

import (
	"errors"
	"fmt"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/TheConnMan/tiny-factory-go-smoke/internal/bookmark"
	"github.com/TheConnMan/tiny-factory-go-smoke/internal/store/memory"
)

func TestSaveAndGet(t *testing.T) {
	s := memory.NewStore()
	created := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	want := bookmark.Bookmark{
		ID:        "1",
		Title:     "Go",
		URL:       "https://go.dev",
		CreatedAt: created,
	}

	if err := s.Save(want); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	got, err := s.Get("1")
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Get() = %+v, want %+v", got, want)
	}

	// Overwriting an existing ID should replace the stored bookmark.
	updated := bookmark.Bookmark{
		ID:        "1",
		Title:     "Go Updated",
		URL:       "https://example.com/updated",
		CreatedAt: created.Add(time.Hour),
	}
	if err := s.Save(updated); err != nil {
		t.Fatalf("Save() overwrite error = %v", err)
	}

	got, err = s.Get("1")
	if err != nil {
		t.Fatalf("Get() after overwrite error = %v", err)
	}
	if !reflect.DeepEqual(got, updated) {
		t.Fatalf("Get() after overwrite = %+v, want %+v", got, updated)
	}

	list := s.List()
	if len(list) != 1 {
		t.Fatalf("List() length after overwrite = %d, want 1", len(list))
	}
	if !reflect.DeepEqual(list[0], updated) {
		t.Fatalf("List()[0] after overwrite = %+v, want %+v", list[0], updated)
	}
}

func TestListSortedByID(t *testing.T) {
	s := memory.NewStore()
	ids := []string{"3", "1", "4", "2"}
	for _, id := range ids {
		if err := s.Save(bookmark.Bookmark{ID: id, Title: "title-" + id, URL: "https://example.com/" + id}); err != nil {
			t.Fatalf("Save(%q) error = %v", id, err)
		}
	}

	list := s.List()
	gotIDs := make([]string, len(list))
	for i, b := range list {
		gotIDs[i] = b.ID
	}
	wantIDs := []string{"1", "2", "3", "4"}
	if !reflect.DeepEqual(gotIDs, wantIDs) {
		t.Fatalf("List() IDs = %v, want %v", gotIDs, wantIDs)
	}
}

func TestDelete(t *testing.T) {
	s := memory.NewStore()
	b := bookmark.Bookmark{ID: "1", Title: "Go", URL: "https://go.dev"}
	if err := s.Save(b); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	if err := s.Delete("1"); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if _, err := s.Get("1"); !errors.Is(err, bookmark.ErrNotFound) {
		t.Fatalf("Get() after Delete error = %v, want %v", err, bookmark.ErrNotFound)
	}
	if list := s.List(); len(list) != 0 {
		t.Fatalf("List() after Delete length = %d, want 0", len(list))
	}
}

func TestNotFound(t *testing.T) {
	s := memory.NewStore()

	if _, err := s.Get("missing"); !errors.Is(err, bookmark.ErrNotFound) {
		t.Fatalf("Get() missing error = %v, want %v", err, bookmark.ErrNotFound)
	}
	if err := s.Delete("missing"); !errors.Is(err, bookmark.ErrNotFound) {
		t.Fatalf("Delete() missing error = %v, want %v", err, bookmark.ErrNotFound)
	}
}

func TestConcurrentAccess(t *testing.T) {
	s := memory.NewStore()
	const goroutines = 8
	const iterations = 100

	var wg sync.WaitGroup
	wg.Add(goroutines)
	for g := 0; g < goroutines; g++ {
		go func(g int) {
			defer wg.Done()
			for i := 0; i < iterations; i++ {
				id := fmt.Sprintf("%d-%d", g, i)
				b := bookmark.Bookmark{ID: id, Title: "title", URL: "https://example.com/" + id}
				if err := s.Save(b); err != nil {
					t.Errorf("Save(%q) error = %v", id, err)
					return
				}
				if got, err := s.Get(id); err != nil {
					t.Errorf("Get(%q) error = %v", id, err)
					return
				} else if got.ID != id {
					t.Errorf("Get(%q) ID = %q", id, got.ID)
					return
				}
				_ = s.List()
				if err := s.Delete(id); err != nil {
					t.Errorf("Delete(%q) error = %v", id, err)
					return
				}
			}
		}(g)
	}
	wg.Wait()
}
