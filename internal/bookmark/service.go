package bookmark

import (
	"errors"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

var (
	ErrNotFound     = errors.New("bookmark not found")
	ErrInvalidTitle = errors.New("title is required")
	ErrInvalidURL   = errors.New("valid http or https url is required")
)

type Bookmark struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	URL       string    `json:"url"`
	CreatedAt time.Time `json:"created_at"`
}

type Store interface {
	Save(b Bookmark) error
	Get(id string) (Bookmark, error)
	List() []Bookmark
	Delete(id string) error
}

type Service struct {
	store Store
	next  atomic.Int64
	now   func() time.Time
}

func NewService(store Store) *Service {
	return &Service{
		store: store,
		now:   func() time.Time { return time.Now().UTC() },
	}
}

func (s *Service) Create(title, rawURL string) (Bookmark, error) {
	title = strings.TrimSpace(title)
	rawURL = strings.TrimSpace(rawURL)
	if title == "" {
		return Bookmark{}, ErrInvalidTitle
	}
	parsed, err := url.ParseRequestURI(rawURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return Bookmark{}, ErrInvalidURL
	}

	b := Bookmark{
		ID:        strconv.FormatInt(s.next.Add(1), 10),
		Title:     title,
		URL:       rawURL,
		CreatedAt: s.now(),
	}
	if err := s.store.Save(b); err != nil {
		return Bookmark{}, err
	}
	return b, nil
}

func (s *Service) Get(id string) (Bookmark, error) {
	return s.store.Get(id)
}

func (s *Service) List() []Bookmark {
	return s.store.List()
}

func (s *Service) Delete(id string) error {
	return s.store.Delete(id)
}
