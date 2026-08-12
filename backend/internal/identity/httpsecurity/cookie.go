package httpsecurity

import (
	"errors"
	"net/http"
	"time"

	"github.com/cutimgboy/travel-china/backend/internal/identity/secret"
)

type Environment string

const (
	EnvironmentProduction  Environment = "production"
	EnvironmentStaging     Environment = "staging"
	EnvironmentDevelopment Environment = "development"
	EnvironmentTest        Environment = "test"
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

func NewCookiePolicy(environment Environment) (CookiePolicy, error) {
	switch environment {
	case EnvironmentProduction, EnvironmentStaging:
		return CookiePolicy{name: secureCookieName, secure: true}, nil
	case EnvironmentDevelopment, EnvironmentTest:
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
	var values []string
	for _, cookie := range request.Cookies() {
		if cookie.Name == p.name {
			values = append(values, cookie.Value)
		}
	}
	if len(values) != 1 || values[0] == "" {
		return secret.SessionToken{}, ErrSessionCookie
	}
	token, err := secret.ParseSessionToken(values[0])
	if err != nil || token.Expose() != values[0] {
		return secret.SessionToken{}, ErrSessionCookie
	}
	return token, nil
}
