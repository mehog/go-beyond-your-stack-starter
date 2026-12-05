package api

import (
	"errors"
	"net/http"

	"github.com/mehog/go-beyond-your-stack/internal/app"
)

type authEmailBody struct {
	Email string `json:"email"`
}

func (s *Server) handleAuthRegister(w http.ResponseWriter, r *http.Request) {
	var body authEmailBody
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	email, err := s.App.RegisterAccount(r.Context(), body.Email)
	if errors.Is(err, app.ErrEmailTaken) {
		writeErr(w, http.StatusConflict, err.Error())
		return
	}
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"email": email})
}

func (s *Server) handleAuthLogin(w http.ResponseWriter, r *http.Request) {
	var body authEmailBody
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	email, err := s.App.LoginAccount(r.Context(), body.Email)
	if errors.Is(err, app.ErrEmailUnknown) {
		writeErr(w, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"email": email})
}

func (s *Server) handleAuthDemo(w http.ResponseWriter, r *http.Request) {
	email, err := s.App.DemoLoginAccount(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"email": email})
}
