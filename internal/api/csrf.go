package api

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
	tokens map[string]string
}

func NewCSRF() *CSRF {
	return &CSRF{tokens: make(map[string]string)}
}

const sessionCookie = "gsid"
const csrfHeader = "X-CSRF-Token"

func (c *CSRF) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, token := c.ensureSession(w, r)
		if r.Method == http.MethodOptions {
			next.ServeHTTP(w, r)
			return
		}
		if isMutating(r.Method) {
			if r.Header.Get(csrfHeader) != token || token == "" {
				writeErr(w, http.StatusForbidden, "invalid csrf token")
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
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    sid,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	return sid, token
}

func isMutating(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}

func newToken() string {
	b := make([]byte, 24)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}
