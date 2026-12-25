package memory

import (
	"slices"
	"sync"

	"github.com/TheConnMan/tiny-factory-go-smoke/internal/bookmark"
)

type Store struct {
	mu    sync.RWMutex
	items map[string]bookmark.Bookmark
}

func NewStore() *Store {
	return &Store{
		items: make(map[string]bookmark.Bookmark),
	}
}

func (s *Store) Save(b bookmark.Bookmark) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items[b.ID] = b
	return nil
}

func (s *Store) Get(id string) (bookmark.Bookmark, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	b, ok := s.items[id]
	if !ok {
		return bookmark.Bookmark{}, bookmark.ErrNotFound
	}
	return b, nil
}

func (s *Store) List() []bookmark.Bookmark {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]bookmark.Bookmark, 0, len(s.items))
	for _, b := range s.items {
		out = append(out, b)
	}
	slices.SortFunc(out, func(a, b bookmark.Bookmark) int {
		if a.ID < b.ID {
			return -1
		}
		if a.ID > b.ID {
			return 1
		}
		return 0
	})
	return out
}

func (s *Store) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.items[id]; !ok {
		return bookmark.ErrNotFound
	}
	delete(s.items, id)
	return nil
}
