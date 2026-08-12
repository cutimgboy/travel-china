package httpsecurity

import (
	"errors"
	"net"
	"net/http"
	"net/url"
	"strings"
)

var ErrRequestSource = errors.New("admin request source rejected")

type SourceValidator struct {
	origin   string
	scheme   string
	hostPort string
}

func (v SourceValidator) Scheme() string { return v.scheme }

func NewSourceValidator(publicOrigin string) (SourceValidator, error) {
	parsed, err := url.Parse(publicOrigin)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" || parsed.User != nil || parsed.Path != "" || parsed.RawQuery != "" || parsed.Fragment != "" {
		return SourceValidator{}, errors.New("invalid admin public origin")
	}
	canonical, err := canonicalHostPort(parsed.Host, parsed.Scheme)
	if err != nil {
		return SourceValidator{}, errors.New("invalid admin public origin")
	}
	return SourceValidator{origin: parsed.Scheme + "://" + parsed.Host, scheme: parsed.Scheme, hostPort: canonical}, nil
}

func (v SourceValidator) Validate(request *http.Request) error {
	target, err := canonicalHostPort(request.Host, v.scheme)
	if err != nil || target != v.hostPort {
		return ErrRequestSource
	}
	if values := request.Header.Values("Sec-Fetch-Site"); len(values) > 1 {
		return ErrRequestSource
	} else if len(values) == 1 {
		switch strings.ToLower(strings.TrimSpace(values[0])) {
		case "same-origin", "same-site", "none":
		case "cross-site":
			return ErrRequestSource
		default:
			return ErrRequestSource
		}
	}
	if safeMethod(request.Method) {
		return nil
	}
	origins := request.Header.Values("Origin")
	if len(origins) > 1 {
		return ErrRequestSource
	}
	if len(origins) == 1 {
		if origins[0] != v.origin {
			return ErrRequestSource
		}
		return nil
	}
	referers := request.Header.Values("Referer")
	if len(referers) != 1 {
		return ErrRequestSource
	}
	referer, err := url.Parse(referers[0])
	if err != nil || referer.Scheme != v.scheme {
		return ErrRequestSource
	}
	hostPort, err := canonicalHostPort(referer.Host, referer.Scheme)
	if err != nil || hostPort != v.hostPort || referer.User != nil {
		return ErrRequestSource
	}
	return nil
}

func safeMethod(method string) bool {
	return method == http.MethodGet || method == http.MethodHead || method == http.MethodOptions
}

func canonicalHostPort(value, scheme string) (string, error) {
	if value == "" || strings.ContainsAny(value, " /\\") {
		return "", errors.New("invalid host")
	}
	host := value
	port := ""
	if parsedHost, parsedPort, err := net.SplitHostPort(value); err == nil {
		host, port = parsedHost, parsedPort
	} else if strings.Count(value, ":") > 1 {
		if ip := net.ParseIP(strings.Trim(value, "[]")); ip == nil {
			return "", errors.New("invalid host")
		}
		host = strings.Trim(value, "[]")
	}
	if port == "" {
		if scheme == "https" {
			port = "443"
		} else {
			port = "80"
		}
	}
	return strings.ToLower(net.JoinHostPort(host, port)), nil
}
