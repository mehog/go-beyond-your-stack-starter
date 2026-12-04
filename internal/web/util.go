package web

import (
	"context"
	"encoding/json"
	"net/url"
)

func jsonDecode(b []byte, v any) error {
	return json.Unmarshal(b, v)
}

func urlQuery(msg string) string {
	return url.QueryEscape(msg)
}

func urlDecode(msg string) (string, error) {
	return url.QueryUnescape(msg)
}

// unused but keeps linter happy if context imported only here
var _ = context.Background
