package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	CookieName  = "csdtht_admin_session"
	sessionTTL  = 7 * 24 * time.Hour
	maxAttempts = 10
	lockWindow  = 15 * time.Minute
)

type attemptRecord struct {
	count   int
	resetAt time.Time
}

type Manager struct {
	adminPassword string
	secret        []byte

	mu       sync.Mutex
	attempts map[string]attemptRecord
}

func New(adminPassword, secret string) *Manager {
	sec := []byte(secret)
	if len(sec) == 0 {
		buf := make([]byte, 32)
		_, _ = rand.Read(buf)
		sec = []byte(hex.EncodeToString(buf))
	}
	return &Manager{
		adminPassword: adminPassword,
		secret:        sec,
		attempts:      make(map[string]attemptRecord),
	}
}

func (m *Manager) CheckPassword(password string) bool {
	if m.adminPassword == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(password), []byte(m.adminPassword)) == 1
}

func (m *Manager) IsRateLimited(r *http.Request) bool {
	ip := clientIP(r)
	m.mu.Lock()
	defer m.mu.Unlock()

	rec, ok := m.attempts[ip]
	if !ok {
		return false
	}
	if time.Now().After(rec.resetAt) {
		delete(m.attempts, ip)
		return false
	}
	return rec.count >= maxAttempts
}

func (m *Manager) RecordFailure(r *http.Request) {
	ip := clientIP(r)
	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now()
	rec, ok := m.attempts[ip]
	if !ok || now.After(rec.resetAt) {
		m.attempts[ip] = attemptRecord{
			count:   1,
			resetAt: now.Add(lockWindow),
		}
		return
	}
	rec.count++
	m.attempts[ip] = rec
}

func (m *Manager) ClearFailures(r *http.Request) {
	ip := clientIP(r)
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.attempts, ip)
}

func (m *Manager) SetSessionCookie(w http.ResponseWriter, r *http.Request) {
	exp := time.Now().Add(sessionTTL).Unix()
	token := m.signToken(exp)

	secure := r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(sessionTTL.Seconds()),
	})
}

func (m *Manager) ClearSessionCookie(w http.ResponseWriter, r *http.Request) {
	secure := r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}

func (m *Manager) IsAuthenticated(r *http.Request) bool {
	c, err := r.Cookie(CookieName)
	if err != nil || c.Value == "" {
		return false
	}
	return m.verifyToken(c.Value)
}

func (m *Manager) RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !m.IsAuthenticated(r) {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"Phiên đăng nhập không hợp lệ hoặc đã hết hạn."}`))
			return
		}
		next(w, r)
	}
}

func (m *Manager) signToken(exp int64) string {
	payload := "admin:" + strconv.FormatInt(exp, 10)
	mac := hmac.New(sha256.New, m.secret)
	_, _ = mac.Write([]byte(payload))
	sig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return base64.RawURLEncoding.EncodeToString([]byte(payload)) + "." + sig
}

func (m *Manager) verifyToken(token string) bool {
	parts := strings.Split(token, ".")
	if len(parts) != 2 {
		return false
	}
	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return false
	}
	payload := string(payloadBytes)

	mac := hmac.New(sha256.New, m.secret)
	_, _ = mac.Write(payloadBytes)
	expectedSig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	if subtle.ConstantTimeCompare([]byte(parts[1]), []byte(expectedSig)) != 1 {
		return false
	}

	fields := strings.Split(payload, ":")
	if len(fields) != 2 || fields[0] != "admin" {
		return false
	}
	exp, err := strconv.ParseInt(fields[1], 10, 64)
	if err != nil {
		return false
	}
	return time.Now().Unix() < exp
}

func clientIP(r *http.Request) string {
	if fwd := r.Header.Get("X-Forwarded-For"); fwd != "" {
		parts := strings.Split(fwd, ",")
		return strings.TrimSpace(parts[0])
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
