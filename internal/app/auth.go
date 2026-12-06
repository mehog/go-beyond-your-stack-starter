package app

import (
	"context"
	"errors"
	"net/mail"
	"strings"

	"github.com/mehog/go-beyond-your-stack/internal/store"
)

var (
	ErrEmailTaken   = errors.New("email already registered")
	ErrEmailUnknown = errors.New("email not found")
)

type AuthResult struct {
	Email     string `json:"email"`
	ProfileID int64  `json:"profileId"`
}

func ValidateEmail(raw string) (string, error) {
	norm := store.NormalizeEmail(raw)
	if norm == "" {
		return "", errors.New("invalid email")
	}
	addr, err := mail.ParseAddress(norm)
	if err != nil {
		return "", errors.New("invalid email")
	}
	clean := strings.ToLower(strings.TrimSpace(addr.Address))
	if clean == "" {
		return "", errors.New("invalid email")
	}
	return clean, nil
}

func (a *API) RegisterAccount(ctx context.Context, rawEmail string) (AuthResult, error) {
	email, err := ValidateEmail(rawEmail)
	if err != nil {
		return AuthResult{}, err
	}
	pid, err := a.Service.Store.RegisterAccount(ctx, email)
	if err != nil {
		if errors.Is(err, store.ErrEmailExists) {
			return AuthResult{}, ErrEmailTaken
		}
		return AuthResult{}, err
	}
	return AuthResult{Email: email, ProfileID: pid}, nil
}

func (a *API) LoginAccount(ctx context.Context, rawEmail string) (AuthResult, error) {
	email, err := ValidateEmail(rawEmail)
	if err != nil {
		return AuthResult{}, err
	}
	ok, err := a.Service.Store.HasEmail(ctx, email)
	if err != nil {
		return AuthResult{}, err
	}
	if !ok {
		return AuthResult{}, ErrEmailUnknown
	}
	pid, err := a.Service.Store.ProfileIDForEmail(ctx, email)
	if err != nil {
		return AuthResult{}, ErrEmailUnknown
	}
	return AuthResult{Email: email, ProfileID: pid}, nil
}

func (a *API) DemoLoginAccount(ctx context.Context) (AuthResult, error) {
	if err := a.Service.Store.EnsureDemoAccount(ctx); err != nil {
		return AuthResult{}, err
	}
	pid, err := a.Service.Store.EnsureDemoProfile(ctx)
	if err != nil {
		return AuthResult{}, err
	}
	if err := a.Service.Store.LinkDemoAccountProfile(ctx, pid); err != nil {
		return AuthResult{}, err
	}
	return AuthResult{Email: store.DemoAccountEmail, ProfileID: pid}, nil
}
