package web

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"sync"
)

type ctxKey int

const csrfCtxKey ctxKey = 1

type CSRF struct {
	mu     sync.Mutex
	tokens map[string]string // cookie value -> token
}

func NewCSRF() *CSRF {
	return &CSRF{tokens: make(map[string]string)}
}

func (c *CSRF) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, token := c.ensureSession(w, r)
		if r.Method == http.MethodPost {
			_ = r.ParseForm()
			if r.FormValue("csrf_token") != token || token == "" {
				http.Error(w, "invalid csrf token", http.StatusForbidden)
				return
			}
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), csrfCtxKey, token)))
	})
}

func (c *CSRF) TokenForRequest(r *http.Request) string {
	if tok, ok := r.Context().Value(csrfCtxKey).(string); ok {
		return tok
	}
	if ck, err := r.Cookie(sessionCookie); err == nil {
		c.mu.Lock()
		defer c.mu.Unlock()
		return c.tokens[ck.Value]
	}
	return ""
}

func (c *CSRF) ensureSession(w http.ResponseWriter, r *http.Request) (sid, token string) {
	if ck, err := r.Cookie(sessionCookie); err == nil && ck.Value != "" {
		c.mu.Lock()
		tok, ok := c.tokens[ck.Value]
		if !ok {
			tok = newToken()
			c.tokens[ck.Value] = tok
		}
		c.mu.Unlock()
		return ck.Value, tok
	}
	sid = newToken()
	token = newToken()
	c.mu.Lock()
	c.tokens[sid] = token
	c.mu.Unlock()
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: sid, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode})
	return sid, token
}

const sessionCookie = "gsid"

func newToken() string {
	b := make([]byte, 24)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}