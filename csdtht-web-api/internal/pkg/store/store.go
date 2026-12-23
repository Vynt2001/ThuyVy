package store

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"csdtht/internal/pkg/models"
)

var ErrImageNotFound = errors.New("image not found")

type Store struct {
	mu          sync.RWMutex
	dataDir     string
	uploadsDir  string
	contentPath string
	content     models.SiteContent
}

func New(dataDir string) (*Store, error) {
	uploadsDir := filepath.Join(dataDir, "uploads")
	if err := os.MkdirAll(uploadsDir, 0o755); err != nil {
		return nil, fmt.Errorf("create uploads dir: %w", err)
	}

	s := &Store{
		dataDir:     dataDir,
		uploadsDir:  uploadsDir,
		contentPath: filepath.Join(dataDir, "content.json"),
	}

	if err := s.loadOrSeed(); err != nil {
		return nil, err
	}

	return s, nil
}

func (s *Store) UploadsDir() string {
	return s.uploadsDir
}

func (s *Store) loadOrSeed() error {
	data, err := os.ReadFile(s.contentPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			s.content = models.DefaultSiteContent()
			return s.writeFileLocked()
		}
		return fmt.Errorf("read content.json: %w", err)
	}

	var content models.SiteContent
	if err := json.Unmarshal(data, &content); err != nil {
		return fmt.Errorf("parse content.json: %w", err)
	}
	normalizeContent(&content)
	s.content = content
	return nil
}

func (s *Store) GetContent() models.SiteContent {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return cloneContent(s.content)
}

func (s *Store) SaveContent(updated models.SiteContent) (models.SiteContent, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	normalizeContent(&updated)
	s.content = updated
	if err := s.writeFileLocked(); err != nil {
		return models.SiteContent{}, err
	}
	return cloneContent(s.content), nil
}

func (s *Store) AddImage(ext string, fileBytes []byte, caption string) (models.GalleryImage, error) {
	id, err := randomID(12)
	if err != nil {
		return models.GalleryImage{}, fmt.Errorf("generate image id: %w", err)
	}

	filename := id + ext
	fullPath := filepath.Join(s.uploadsDir, filename)
	if err := os.WriteFile(fullPath, fileBytes, 0o644); err != nil {
		return models.GalleryImage{}, fmt.Errorf("save image file: %w", err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	img := models.GalleryImage{
		ID:      id,
		URL:     "/uploads/" + filename,
		Caption: strings.TrimSpace(caption),
		IsCover: len(s.content.Gallery) == 0,
		Order:   len(s.content.Gallery),
	}

	s.content.Gallery = append(s.content.Gallery, img)
	if err := s.writeFileLocked(); err != nil {
		_ = os.Remove(fullPath)
		return models.GalleryImage{}, err
	}

	return img, nil
}

func (s *Store) DeleteImage(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	idx := -1
	for i, img := range s.content.Gallery {
		if img.ID == id {
			idx = i
			break
		}
	}
	if idx == -1 {
		return ErrImageNotFound
	}

	target := s.content.Gallery[idx]
	s.content.Gallery = append(s.content.Gallery[:idx], s.content.Gallery[idx+1:]...)

	for i := range s.content.Gallery {
		s.content.Gallery[i].Order = i
	}
	if target.IsCover && len(s.content.Gallery) > 0 {
		s.content.Gallery[0].IsCover = true
	}

	if err := s.writeFileLocked(); err != nil {
		return err
	}

	if strings.HasPrefix(target.URL, "/uploads/") {
		base := filepath.Base(target.URL)
		if base != "." && base != "/" {
			_ = os.Remove(filepath.Join(s.uploadsDir, base))
		}
	}

	return nil
}

func (s *Store) SetBannerImage(ext string, fileBytes []byte) (string, error) {
	id, err := randomID(12)
	if err != nil {
		return "", fmt.Errorf("generate banner id: %w", err)
	}

	filename := "banner-" + id + ext
	fullPath := filepath.Join(s.uploadsDir, filename)
	if err := os.WriteFile(fullPath, fileBytes, 0o644); err != nil {
		return "", fmt.Errorf("save banner file: %w", err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	oldURL := s.content.BannerImage
	newURL := "/uploads/" + filename
	s.content.BannerImage = newURL

	if err := s.writeFileLocked(); err != nil {
		s.content.BannerImage = oldURL
		_ = os.Remove(fullPath)
		return "", err
	}

	if strings.HasPrefix(oldURL, "/uploads/") {
		base := filepath.Base(oldURL)
		if base != "." && base != "/" && base != filename {
			_ = os.Remove(filepath.Join(s.uploadsDir, base))
		}
	}

	return newURL, nil
}

func (s *Store) DeleteBannerImage() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	oldURL := s.content.BannerImage
	if oldURL == "" {
		return nil
	}
	s.content.BannerImage = ""
	if err := s.writeFileLocked(); err != nil {
		s.content.BannerImage = oldURL
		return err
	}

	if strings.HasPrefix(oldURL, "/uploads/") {
		base := filepath.Base(oldURL)
		if base != "." && base != "/" {
			_ = os.Remove(filepath.Join(s.uploadsDir, base))
		}
	}
	return nil
}

func (s *Store) writeFileLocked() error {
	encoded, err := json.MarshalIndent(s.content, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal content: %w", err)
	}

	tmpPath := s.contentPath + ".tmp"
	if err := os.WriteFile(tmpPath, encoded, 0o644); err != nil {
		return fmt.Errorf("write temp content: %w", err)
	}

	// On Windows os.Rename fails if destination exists in some cases; remove fallback if needed.
	if err := os.Rename(tmpPath, s.contentPath); err != nil {
		_ = os.Remove(s.contentPath)
		if err2 := os.Rename(tmpPath, s.contentPath); err2 != nil {
			return fmt.Errorf("replace content.json: %w", err2)
		}
	}
	return nil
}

func normalizeContent(c *models.SiteContent) {
	if c.Programs == nil {
		c.Programs = []models.Program{}
	}
	for i := range c.Programs {
		if c.Programs[i].Items == nil {
			c.Programs[i].Items = []string{}
		}
	}
	if c.Facilities == nil {
		c.Facilities = []string{}
	}
	if c.Gallery == nil {
		c.Gallery = []models.GalleryImage{}
	}
	if c.BannerConfig.Zoom == 0 && c.BannerConfig.Height == "" {
		c.BannerConfig = models.DefaultBannerConfig()
	} else {
		if c.BannerConfig.PosX < 0 {
			c.BannerConfig.PosX = 0
		} else if c.BannerConfig.PosX > 100 {
			c.BannerConfig.PosX = 100
		}
		if c.BannerConfig.PosY < 0 {
			c.BannerConfig.PosY = 0
		} else if c.BannerConfig.PosY > 100 {
			c.BannerConfig.PosY = 100
		}
		if c.BannerConfig.Zoom < 100 {
			c.BannerConfig.Zoom = 100
		} else if c.BannerConfig.Zoom > 160 {
			c.BannerConfig.Zoom = 160
		}
		if c.BannerConfig.Overlay < 0 {
			c.BannerConfig.Overlay = 0
		} else if c.BannerConfig.Overlay > 90 {
			c.BannerConfig.Overlay = 90
		}
		switch c.BannerConfig.Height {
		case "compact", "normal", "tall":
		default:
			c.BannerConfig.Height = "normal"
		}
	}

	sort.SliceStable(c.Gallery, func(i, j int) bool {
		return c.Gallery[i].Order < c.Gallery[j].Order
	})

	coverFound := false
	for i := range c.Gallery {
		c.Gallery[i].Order = i
		if c.Gallery[i].IsCover {
			if coverFound {
				c.Gallery[i].IsCover = false
			} else {
				coverFound = true
			}
		}
	}
}

func cloneContent(c models.SiteContent) models.SiteContent {
	out := c
	out.Programs = make([]models.Program, len(c.Programs))
	for i, p := range c.Programs {
		pCopy := p
		pCopy.Items = append([]string(nil), p.Items...)
		out.Programs[i] = pCopy
	}
	out.Facilities = append([]string(nil), c.Facilities...)
	out.Gallery = append([]models.GalleryImage(nil), c.Gallery...)
	return out
}

func randomID(byteLen int) (string, error) {
	b := make([]byte, byteLen)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
