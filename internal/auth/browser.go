package auth

import (
	"net"
	"net/http"
	"time"
)

const (
	BrowserPath                  = "/api/browser"
	browserCookieName            = "skillsprint_browser_session"
	partitionedBrowserCookieName = "__Secure-skillsprint_browser_session"
)

// BrowserSessions manages the cookie for the configured browser session mode.
type BrowserSessions struct {
	Partitioned bool
}

func (s BrowserSessions) cookieName() string {
	if s.Partitioned {
		return partitionedBrowserCookieName
	}
	return browserCookieName
}

func (s BrowserSessions) Token(r *http.Request) string {
	cookie, err := r.Cookie(s.cookieName())
	if err != nil || len(cookie.Value) != 64 {
		return ""
	}
	return cookie.Value
}

// Set replaces the browser cookie or clears it when token is empty.
func (s BrowserSessions) Set(w http.ResponseWriter, r *http.Request, token string) {
	host := r.Host
	if hostname, _, err := net.SplitHostPort(host); err == nil {
		host = hostname
	}
	// Keep Secure on public hosts even when a reverse proxy terminates TLS.
	cookie := &http.Cookie{
		Name:     s.cookieName(),
		Value:    token,
		Path:     BrowserPath,
		MaxAge:   int(SessionLifetime.Seconds()),
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Secure:   r.TLS != nil || host != "localhost",
	}
	if s.Partitioned {
		cookie.SameSite = http.SameSiteNoneMode
		cookie.Secure = true
		cookie.Partitioned = true
	}
	if token == "" {
		cookie.MaxAge = -1
		cookie.Expires = time.Unix(0, 0).UTC()
	}
	http.SetCookie(w, cookie)
}
