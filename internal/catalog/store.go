package catalog

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type Product struct {
	ID               string    "json:\"id\""
	Name             string    "json:\"name\""
	Category         string    "json:\"category\""
	Description      string    "json:\"description\""
	ImageURL         string    "json:\"image_url\""
	DesiredPriceCents int64    "json:\"desired_price_cents\""
	AcceptOffers     bool      "json:\"accept_offers\""
	ModelURL         string    "json:\"model_url,omitempty\""
	CreatedAt        time.Time "json:\"created_at\""
}

type Settings struct {
	Name     string "json:\"name\""
	Tagline  string "json:\"tagline\""
	Banner   string "json:\"banner\""
	Currency string "json:\"currency\""
}

type Catalog struct {
	Settings Settings  "json:\"settings\""
	Products []Product "json:\"products\""
}

type Store struct {
	mu   sync.RWMutex
	path string
	data Catalog
}

func Open(path string) (*Store, error) {
	s := &Store{path: path, data: Catalog{
		Settings: Settings{Name: "My Wishlist", Tagline: "My little internet clubhouse", Currency: "USD"},
		Products: []Product{},
	}}
	raw, err := os.ReadFile(path)
	if err == nil {
		if err := json.Unmarshal(raw, &s.data); err != nil {
			return nil, err
		}
		if s.data.Products == nil {
			s.data.Products = []Product{}
		}
		if s.data.Settings.Currency == "" {
			s.data.Settings.Currency = "USD"
		}
		return s, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if err := s.saveLocked(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Store) Snapshot() Catalog {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := Catalog{Settings: s.data.Settings, Products: append([]Product(nil), s.data.Products...)}
	sort.Slice(out.Products, func(i, j int) bool {
		return strings.ToLower(out.Products[i].Name) < strings.ToLower(out.Products[j].Name)
	})
	return out
}

func (s *Store) UpsertProduct(product Product) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	found := false
	for i := range s.data.Products {
		if s.data.Products[i].ID == product.ID && product.ID != "" {
			product.CreatedAt = s.data.Products[i].CreatedAt
			s.data.Products[i] = product
			found = true
			break
		}
	}
	if !found {
		s.data.Products = append(s.data.Products, product)
	}
	return s.saveLocked()
}

func (s *Store) DeleteProduct(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.data.Products {
		if s.data.Products[i].ID == id {
			s.data.Products = append(s.data.Products[:i], s.data.Products[i+1:]...)
			return s.saveLocked()
		}
	}
	return nil
}

func (s *Store) UpdateSettings(settings Settings) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.Settings = settings
	return s.saveLocked()
}

func (s *Store) Product(id string) (Product, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, product := range s.data.Products {
		if product.ID == id {
			return product, true
		}
	}
	return Product{}, false
}

func (s *Store) saveLocked() error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o750); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return err
	}
	temp := s.path + ".tmp"
	if err := os.WriteFile(temp, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(temp, s.path)
}
