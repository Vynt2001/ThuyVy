package controllers

import (
	"encoding/json"
	"io"
	"net/http"

	"csdtht/internal/pkg/auth"
)

type AuthController struct {
	auth *auth.Manager
}

func NewAuthController(am *auth.Manager) *AuthController {
	return &AuthController{auth: am}
}

func (c *AuthController) Login(w http.ResponseWriter, r *http.Request) {
	if c.auth.IsRateLimited(r) {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{
			"error": "Bạn đã nhập sai mật khẩu quá nhiều lần. Vui lòng thử lại sau 15 phút.",
		})
		return
	}

	var body struct {
		Password string `json:"password"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Dữ liệu đăng nhập không hợp lệ."})
		return
	}

	if !c.auth.CheckPassword(body.Password) {
		c.auth.RecordFailure(r)
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Mật khẩu quản trị không đúng."})
		return
	}

	c.auth.ClearFailures(r)
	c.auth.SetSessionCookie(w, r)
	writeJSON(w, http.StatusOK, map[string]bool{"authenticated": true})
}

func (c *AuthController) Logout(w http.ResponseWriter, r *http.Request) {
	c.auth.ClearSessionCookie(w, r)
	writeJSON(w, http.StatusOK, map[string]bool{"authenticated": false})
}

func (c *AuthController) Me(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]bool{
		"authenticated": c.auth.IsAuthenticated(r),
	})
}
