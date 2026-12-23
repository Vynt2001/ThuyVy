package controllers

import (
	"fmt"
	"html"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"csdtht/internal/pkg/store"
)

type FrontendController struct {
	store     *store.Store
	staticDir string
}

func NewFrontendController(st *store.Store, staticDir string) *FrontendController {
	return &FrontendController{
		store:     st,
		staticDir: staticDir,
	}
}

func (fc *FrontendController) Serve(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "API không tồn tại."})
		return
	}

	if fc.staticDir == "" {
		http.NotFound(w, r)
		return
	}

	cleanPath := filepath.Clean(strings.TrimPrefix(r.URL.Path, "/"))
	if cleanPath != "." && !strings.HasPrefix(cleanPath, "..") {
		candidate := filepath.Join(fc.staticDir, cleanPath)
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			if strings.HasPrefix(r.URL.Path, "/assets/") {
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			}
			http.ServeFile(w, r, candidate)
			return
		}
	}

	indexPath := filepath.Join(fc.staticDir, "index.html")
	rawHTML, err := os.ReadFile(indexPath)
	if err != nil {
		http.Error(w, "Chưa build giao diện frontend. Hãy chạy `npm run build` trong thư mục csdtht-web.", http.StatusServiceUnavailable)
		return
	}

	rendered := fc.injectSEOTags(string(rawHTML), r)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write([]byte(rendered))
}

func (fc *FrontendController) injectSEOTags(doc string, r *http.Request) string {
	c := fc.store.GetContent()
	title := c.SiteName
	if strings.HasPrefix(r.URL.Path, "/admin") {
		title = "Quản trị – " + c.SiteName
	}

	desc := strings.TrimSpace(c.SeoDescription)
	if desc == "" {
		desc = fmt.Sprintf("%s – %s. %s", c.SiteName, c.Address, c.Highlight)
	}

	ogImage := ""
	for _, img := range c.Gallery {
		if img.IsCover {
			ogImage = img.URL
			break
		}
	}
	if ogImage == "" && c.BannerImage != "" {
		ogImage = c.BannerImage
	}
	if ogImage == "" && len(c.Gallery) > 0 {
		ogImage = c.Gallery[0].URL
	}
	if ogImage != "" && strings.HasPrefix(ogImage, "/") {
		scheme := "http"
		if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
			scheme = "https"
		}
		if r.Host != "" {
			ogImage = fmt.Sprintf("%s://%s%s", scheme, r.Host, ogImage)
		}
	}

	var b strings.Builder
	b.WriteString(fmt.Sprintf("<title>%s</title>\n", html.EscapeString(title)))
	b.WriteString(fmt.Sprintf(`    <meta name="description" content="%s" />`+"\n", html.EscapeString(desc)))
	b.WriteString(`    <meta property="og:type" content="website" />` + "\n")
	b.WriteString(fmt.Sprintf(`    <meta property="og:title" content="%s" />`+"\n", html.EscapeString(title)))
	b.WriteString(fmt.Sprintf(`    <meta property="og:description" content="%s" />`+"\n", html.EscapeString(desc)))
	if ogImage != "" {
		b.WriteString(fmt.Sprintf(`    <meta property="og:image" content="%s" />`+"\n", html.EscapeString(ogImage)))
	}

	const marker = "<!-- SEO_META -->"
	if strings.Contains(doc, marker) {
		return strings.Replace(doc, marker, b.String(), 1)
	}
	return doc
}
