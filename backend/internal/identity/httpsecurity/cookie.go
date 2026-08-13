package httpsecurity

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/identity/secret"
)

type Environment string
type Transport string

const (
	EnvironmentProduction  Environment = "production"
	EnvironmentStaging     Environment = "staging"
	EnvironmentDevelopment Environment = "development"
	EnvironmentTest        Environment = "test"
)

const (
	TransportHTTP  Transport = "http"
	TransportHTTPS Transport = "https"
)

const (
	secureCookieName = "__Host-travel_china_admin_session"
	localCookieName  = "travel_china_admin_session"
)

var ErrSessionCookie = errors.New("invalid admin Session cookie")

type CookiePolicy struct {
	name   string
	secure bool
}

func NewCookiePolicy(environment Environment, transport Transport) (CookiePolicy, error) {
	if transport != TransportHTTP && transport != TransportHTTPS {
		return CookiePolicy{}, errors.New("unsupported admin Cookie transport")
	}
	switch environment {
	case EnvironmentProduction, EnvironmentStaging:
		if transport != TransportHTTPS {
			return CookiePolicy{}, errors.New("secure admin Cookie requires HTTPS")
		}
		return CookiePolicy{name: secureCookieName, secure: true}, nil
	case EnvironmentDevelopment, EnvironmentTest:
		if transport == TransportHTTPS {
			return CookiePolicy{name: secureCookieName, secure: true}, nil
		}
		return CookiePolicy{name: localCookieName}, nil
	default:
		return CookiePolicy{}, errors.New("unsupported admin Cookie environment")
	}
}

func (p CookiePolicy) Name() string { return p.name }
func (p CookiePolicy) Secure() bool { return p.secure }

func (p CookiePolicy) SetHeader(token secret.SessionToken) string {
	return (&http.Cookie{Name: p.name, Value: token.Expose(), Path: "/", Secure: p.secure, HttpOnly: true, SameSite: http.SameSiteStrictMode}).String()
}

func (p CookiePolicy) ClearHeader() string {
	return (&http.Cookie{Name: p.name, Path: "/", Secure: p.secure, HttpOnly: true, SameSite: http.SameSiteStrictMode, MaxAge: -1, Expires: time.Unix(1, 0).UTC()}).String()
}

func (p CookiePolicy) Read(request *http.Request) (secret.SessionToken, error) {
	const maxCookieHeaderBytes = 8 << 10
	const maxCookieFragments = 64
	var target string
	targetCount, fragments, total := 0, 0, 0
	valid := true
	for _, line := range request.Header.Values("Cookie") {
		total += len(line)
		if total > maxCookieHeaderBytes {
			valid = false
		}
		for _, raw := range strings.Split(line, ";") {
			fragments++
			fragment := strings.Trim(raw, " \t")
			separator := strings.IndexByte(fragment, '=')
			if fragments > maxCookieFragments || separator <= 0 {
				valid = false
				continue
			}
			name, value := fragment[:separator], fragment[separator+1:]
			if !validCookieName(name) || !validCookieValue(value) {
				valid = false
			}
			if name == p.name {
				targetCount++
				target = value
			}
		}
	}
	if !valid || targetCount != 1 || target == "" {
		return secret.SessionToken{}, ErrSessionCookie
	}
	token, err := secret.ParseSessionToken(target)
	if err != nil || token.Expose() != target {
		return secret.SessionToken{}, ErrSessionCookie
	}
	return token, nil
}

func validCookieName(value string) bool {
	if value == "" {
		return false
	}
	for index := 0; index < len(value); index++ {
		character := value[index]
		if character <= 0x20 || character >= 0x7f || strings.ContainsRune("()<>@,;:\\\"/[]?={}\t", rune(character)) {
			return false
		}
	}
	return true
}

func validCookieValue(value string) bool {
	if value == "" {
		return false
	}
	for index := 0; index < len(value); index++ {
		character := value[index]
		if character != 0x21 && (character < 0x23 || character > 0x2b) && (character < 0x2d || character > 0x3a) && (character < 0x3c || character > 0x5b) && (character < 0x5d || character > 0x7e) {
			return false
		}
	}
	return true
}
