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

func (a *API) RegisterAccount(ctx context.Context, rawEmail string) (string, error) {
	email, err := ValidateEmail(rawEmail)
	if err != nil {
		return "", err
	}
	if err := a.Service.Store.RegisterEmail(ctx, email); err != nil {
		if errors.Is(err, store.ErrEmailExists) {
			return "", ErrEmailTaken
		}
		return "", err
	}
	return email, nil
}

func (a *API) LoginAccount(ctx context.Context, rawEmail string) (string, error) {
	email, err := ValidateEmail(rawEmail)
	if err != nil {
		return "", err
	}
	ok, err := a.Service.Store.HasEmail(ctx, email)
	if err != nil {
		return "", err
	}
	if !ok {
		return "", ErrEmailUnknown
	}
	return email, nil
}

func (a *API) DemoLoginAccount(ctx context.Context) (string, error) {
	if err := a.Service.Store.EnsureDemoAccount(ctx); err != nil {
		return "", err
	}
	return store.DemoAccountEmail, nil
}
