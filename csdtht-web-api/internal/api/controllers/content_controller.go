package controllers

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"csdtht/internal/pkg/models"
	"csdtht/internal/pkg/store"
)

const maxUploadSize = 10 << 20 // 10 MB

type ContentController struct {
	store *store.Store
}

func NewContentController(st *store.Store) *ContentController {
	return &ContentController{store: st}
}

func (c *ContentController) Health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (c *ContentController) GetContent(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, c.store.GetContent())
}

func (c *ContentController) UpdateContent(w http.ResponseWriter, r *http.Request) {
	var payload models.SiteContent
	if err := json.NewDecoder(io.LimitReader(r.Body, 2<<20)).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Dữ liệu gửi lên không đúng định dạng JSON."})
		return
	}

	payload.SiteName = strings.TrimSpace(payload.SiteName)
	if payload.SiteName == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Tên cơ sở không được để trống."})
		return
	}

	saved, err := c.store.SaveContent(payload)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Không thể lưu dữ liệu. Vui lòng thử lại."})
		return
	}

	writeJSON(w, http.StatusOK, saved)
}

func (c *ContentController) UploadImage(w http.ResponseWriter, r *http.Request) {
	data, ext, ok := readUploadedImage(w, r, "Ảnh vượt quá dung lượng tối đa 10MB.")
	if !ok {
		return
	}

	caption := r.FormValue("caption")
	img, err := c.store.AddImage(ext, data, caption)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Không thể lưu hình ảnh."})
		return
	}

	writeJSON(w, http.StatusCreated, img)
}

func (c *ContentController) DeleteImage(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Thiếu mã hình ảnh."})
		return
	}

	if err := c.store.DeleteImage(id); err != nil {
		if errors.Is(err, store.ErrImageNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "Không tìm thấy hình ảnh."})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Không thể xóa hình ảnh."})
		return
	}

	writeJSON(w, http.StatusOK, map[string]bool{"deleted": true})
}

func (c *ContentController) UploadBanner(w http.ResponseWriter, r *http.Request) {
	data, ext, ok := readUploadedImage(w, r, "Ảnh banner vượt quá dung lượng tối đa 10MB.")
	if !ok {
		return
	}

	bannerURL, err := c.store.SetBannerImage(ext, data)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Không thể lưu ảnh banner."})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"bannerImage": bannerURL})
}

func (c *ContentController) DeleteBanner(w http.ResponseWriter, _ *http.Request) {
	if err := c.store.DeleteBannerImage(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Không thể xóa ảnh banner."})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"bannerImage": ""})
}

func (c *ContentController) ServeUpload(w http.ResponseWriter, r *http.Request) {
	filename := filepath.Base(r.PathValue("filename"))
	if filename == "." || filename == "/" || filename == "" {
		http.NotFound(w, r)
		return
	}

	fullPath := filepath.Join(c.store.UploadsDir(), filename)
	if _, err := os.Stat(fullPath); err != nil {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	http.ServeFile(w, r, fullPath)
}

func readUploadedImage(w http.ResponseWriter, r *http.Request, limitErrMsg string) ([]byte, string, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)
	if err := r.ParseMultipartForm(maxUploadSize); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": limitErrMsg})
		return nil, "", false
	}

	file, _, err := r.FormFile("file")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Vui lòng chọn một tệp hình ảnh."})
		return nil, "", false
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, maxUploadSize+1))
	if err != nil || len(data) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Không thể đọc tệp hình ảnh."})
		return nil, "", false
	}
	if len(data) > maxUploadSize {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": limitErrMsg})
		return nil, "", false
	}

	ext, ok := allowedImageExt(http.DetectContentType(data))
	if !ok {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Chỉ hỗ trợ định dạng ảnh WebP, JPEG hoặc PNG."})
		return nil, "", false
	}

	return data, ext, true
}

func allowedImageExt(contentType string) (string, bool) {
	switch contentType {
	case "image/webp":
		return ".webp", true
	case "image/jpeg":
		return ".jpg", true
	case "image/png":
		return ".png", true
	default:
		return "", false
	}
}
