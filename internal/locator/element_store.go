package locator

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"gorpa/internal/models"
)

type ElementStore struct {
	dir string
}

func NewElementStore(dir string) *ElementStore {
	os.MkdirAll(dir, 0755)
	return &ElementStore{dir: dir}
}

func (s *ElementStore) Save(site, name string, loc *models.Locator) error {
	path := s.sitePath(site)
	data := make(map[string]map[string]*models.Locator)
	s.loadFile(path, data)

	if data[site] == nil {
		data[site] = make(map[string]*models.Locator)
	}
	data[site][name] = loc

	return s.saveFile(path, data)
}

func (s *ElementStore) Load(site, name string) (*models.Locator, error) {
	path := s.sitePath(site)
	data := make(map[string]map[string]*models.Locator)
	s.loadFile(path, data)

	if data[site] == nil || data[site][name] == nil {
		return nil, fmt.Errorf("element not found: %s/%s", site, name)
	}
	return data[site][name], nil
}

func (s *ElementStore) List(site string) map[string]*models.Locator {
	path := s.sitePath(site)
	data := make(map[string]map[string]*models.Locator)
	s.loadFile(path, data)
	if data[site] == nil {
		return make(map[string]*models.Locator)
	}
	return data[site]
}

func (s *ElementStore) Delete(site, name string) error {
	path := s.sitePath(site)
	data := make(map[string]map[string]*models.Locator)
	s.loadFile(path, data)
	if data[site] != nil {
		delete(data[site], name)
	}
	return s.saveFile(path, data)
}

func (s *ElementStore) sitePath(site string) string {
	return filepath.Join(s.dir, fmt.Sprintf("%s.json", site))
}

func (s *ElementStore) loadFile(path string, data map[string]map[string]*models.Locator) {
	content, err := os.ReadFile(path)
	if err != nil {
		return
	}
	json.Unmarshal(content, &data)
}

func (s *ElementStore) saveFile(path string, data map[string]map[string]*models.Locator) error {
	content, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, content, 0644)
}