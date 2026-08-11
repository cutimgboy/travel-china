package publicapi

import (
	"fmt"
	"net/url"
	"strings"
)

// PublicMediaURLResolver turns a governed public-media storage key into a
// delivery URL. Storage keys must remain inside the transport boundary.
type PublicMediaURLResolver interface {
	Resolve(storageKey string) (string, error)
}

type BaseURLMediaResolver struct {
	base *url.URL
}

func NewBaseURLMediaResolver(raw string) (*BaseURLMediaResolver, error) {
	base, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("parse public media base URL: %w", err)
	}
	if base.Scheme != "http" && base.Scheme != "https" || base.Host == "" || base.User != nil || base.RawQuery != "" || base.ForceQuery || base.Fragment != "" {
		return nil, fmt.Errorf("public media base URL must be an http(s) URL without credentials, query, or fragment")
	}
	base.Path = strings.TrimSuffix(base.Path, "/") + "/"
	base.RawPath = strings.TrimSuffix(base.EscapedPath(), "/") + "/"
	return &BaseURLMediaResolver{base: base}, nil
}

func (r *BaseURLMediaResolver) Resolve(storageKey string) (string, error) {
	if r == nil || r.base == nil {
		return "", fmt.Errorf("public media resolver is not configured")
	}
	if storageKey == "" || strings.HasPrefix(storageKey, "/") || strings.Contains(storageKey, "\\") {
		return "", fmt.Errorf("invalid public media storage key")
	}
	parts := strings.Split(storageKey, "/")
	escaped := make([]string, 0, len(parts))
	for _, part := range parts {
		if part == "" || part == "." || part == ".." {
			return "", fmt.Errorf("invalid public media storage key")
		}
		escaped = append(escaped, url.PathEscape(part))
	}
	result := *r.base
	result.Path = r.base.Path + strings.Join(parts, "/")
	result.RawPath = r.base.EscapedPath() + strings.Join(escaped, "/")
	if !strings.HasPrefix(result.EscapedPath(), r.base.EscapedPath()) {
		return "", fmt.Errorf("public media storage key escaped configured path prefix")
	}
	return result.String(), nil
}
