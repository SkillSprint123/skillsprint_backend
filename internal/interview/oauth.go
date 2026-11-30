package interview

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

func (g *GigaChat) accessToken(ctx context.Context) (string, error) {
	if g.config.CloudAPIKey != "" {
		return g.config.CloudAPIKey, nil
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.token != "" && time.Now().Add(time.Minute).Before(g.expires) {
		return g.token, nil
	}
	uuidBytes := make([]byte, 16)
	if _, err := rand.Read(uuidBytes); err != nil {
		return "", err
	}
	uuidBytes[6] = (uuidBytes[6] & 15) | 64
	uuidBytes[8] = (uuidBytes[8] & 63) | 128
	requestID := fmt.Sprintf("%x-%x-%x-%x-%x", uuidBytes[:4], uuidBytes[4:6], uuidBytes[6:8], uuidBytes[8:10], uuidBytes[10:])
	body := url.Values{"scope": {g.config.Scope}}.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.config.OAuthURL, strings.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("RqUID", requestID)
	req.Header.Set("Authorization", "Basic "+g.config.Credentials)
	resp, err := g.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("%w: OAuth connection failed", ErrUnavailable)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("%w: OAuth HTTP %d", ErrUnavailable, resp.StatusCode)
	}
	var result oauthResponse
	if err = json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&result); err != nil || result.AccessToken == "" {
		return "", fmt.Errorf("%w: invalid OAuth response", ErrUnavailable)
	}
	// GigaChat documents expires_at in both Unix seconds and milliseconds.
	expires := time.UnixMilli(result.ExpiresAt)
	if result.ExpiresAt < 1_000_000_000_000 {
		expires = time.Unix(result.ExpiresAt, 0)
	}
	if !expires.After(time.Now()) {
		return "", fmt.Errorf("%w: invalid OAuth response", ErrUnavailable)
	}
	g.token = result.AccessToken
	g.expires = expires
	return g.token, nil
}
