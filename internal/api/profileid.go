package api

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/mehog/go-beyond-your-stack/internal/store"
)

const profileIDHeader = "X-Profile-Id"

func profileIDFromRequest(ctx context.Context, r *http.Request, st *store.Store) (int64, error) {
	raw := r.Header.Get(profileIDHeader)
	if raw == "" {
		return 0, errors.New("X-Profile-Id required")
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("invalid X-Profile-Id")
	}
	ok, err := st.ProfileExists(ctx, id)
	if err != nil {
		return 0, err
	}
	if !ok {
		return 0, errors.New("unknown profile")
	}
	return id, nil
}

func (s *Server) requireProfileID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := profileIDFromRequest(r.Context(), r, s.App.Service.Store)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return 0, false
	}
	return id, true
}
