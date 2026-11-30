package auth

import (
	"net"
	"net/http"
	"time"
)

const (
	BrowserPath       = "/api/browser"
	browserCookieName = "skillsprint_browser_session"
)

func BrowserSessionToken(r *http.Request) string {
	cookie, err := r.Cookie(browserCookieName)
	if err != nil || len(cookie.Value) != 64 {
		return ""
	}
	return cookie.Value
}

// SetBrowserSession replaces the browser cookie or clears it when token is empty.
func SetBrowserSession(w http.ResponseWriter, r *http.Request, token string) {
	host := r.Host
	if hostname, _, err := net.SplitHostPort(host); err == nil {
		host = hostname
	}
	// Keep Secure on public hosts even when a reverse proxy terminates TLS.
	cookie := &http.Cookie{
		Name:     browserCookieName,
		Value:    token,
		Path:     BrowserPath,
		MaxAge:   int(SessionLifetime.Seconds()),
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Secure:   r.TLS != nil || host != "localhost",
	}
	if token == "" {
		cookie.MaxAge = -1
		cookie.Expires = time.Unix(0, 0).UTC()
	}
	http.SetCookie(w, cookie)
}
