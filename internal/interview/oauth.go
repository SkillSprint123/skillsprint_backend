package interview

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"strings"
	"syscall"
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
	resp, err := g.requestToken(ctx)
	if err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		if transientOAuthError(err) {
			log.Printf("OAuth connection failed (%s), retrying once", oauthFailure(err))
			resp, err = g.requestToken(ctx)
		}
	}
	if err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return "", fmt.Errorf("%w: OAuth connection failed (%s)", ErrUnavailable, oauthFailure(err))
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

func transientOAuthError(err error) bool {
	var networkErr net.Error
	return (errors.As(err, &networkErr) && networkErr.Timeout()) ||
		errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, syscall.ECONNRESET)
}

// Never log request URLs, headers or arbitrary transport error messages.
func oauthFailure(err error) string {
	var dnsErr *net.DNSError
	var opErr *net.OpError
	var networkErr net.Error
	switch {
	case errors.As(err, &dnsErr):
		return "DNS lookup failed"
	case errors.As(err, &opErr):
		return fmt.Sprintf("%s: %T, timeout=%t", opErr.Op, opErr.Err, opErr.Timeout())
	case errors.As(err, &networkErr) && networkErr.Timeout():
		return "timeout"
	case errors.Is(err, io.EOF), errors.Is(err, io.ErrUnexpectedEOF):
		return "unexpected EOF"
	default:
		return fmt.Sprintf("%T", errors.Unwrap(err))
	}
}

func (g *GigaChat) requestToken(ctx context.Context) (*http.Response, error) {
	uuidBytes := make([]byte, 16)
	if _, err := rand.Read(uuidBytes); err != nil {
		return nil, err
	}
	uuidBytes[6] = (uuidBytes[6] & 15) | 64
	uuidBytes[8] = (uuidBytes[8] & 63) | 128
	requestID := fmt.Sprintf("%x-%x-%x-%x-%x", uuidBytes[:4], uuidBytes[4:6], uuidBytes[6:8], uuidBytes[8:10], uuidBytes[10:])
	body := url.Values{"scope": {g.config.Scope}}.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.config.OAuthURL, strings.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("RqUID", requestID)
	req.Header.Set("Authorization", "Basic "+g.config.Credentials)
	return g.client.Do(req)
}
