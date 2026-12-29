package sso

import (
	"app/services"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"go.laravel.com/cache"
)

const (
	introspectCacheTTL = 5 * time.Second
	maxResponseSize    = 1 << 20 // 1 MB
)

type SSOClientService interface {
	GeneratePKCE() (verifier, challenge string, err error)
	GenerateState() (string, error)
	BuildAuthorizeURL(state, codeChallenge string) string

	ExchangeCode(
		ctx context.Context,
		code, codeVerifier string,
	) (*TokenResponse, error)

	GetUserInfo(
		ctx context.Context,
		accessToken string,
	) (*UserInfo, error)

	Introspect(
		ctx context.Context,
		token string,
	) (*IntrospectResponse, error)
}

type ssoClientService struct {
	cfg        services.SSO
	httpClient *http.Client
	// cache      *redis.Cache
}

func NewSSOClientService(cfg services.SSO) SSOClientService {
	return &ssoClientService{
		cfg: cfg,
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:          100,
				MaxIdleConnsPerHost:   20,
				IdleConnTimeout:       90 * time.Second,
				TLSHandshakeTimeout:   5 * time.Second,
				ResponseHeaderTimeout: 10 * time.Second,
			},
		},
	}
}

// GeneratePKCE creates a PKCE verifier and S256 challenge.
func (c *ssoClientService) GeneratePKCE() (
	verifier, challenge string,
	err error,
) {
	buf := make([]byte, 32)

	if _, err = rand.Read(buf); err != nil {
		return "", "", err
	}

	verifier = base64.RawURLEncoding.EncodeToString(buf)

	sum := sha256.Sum256([]byte(verifier))
	challenge = base64.RawURLEncoding.EncodeToString(sum[:])

	return verifier, challenge, nil
}

// GenerateState generates a cryptographically secure state.
func (c *ssoClientService) GenerateState() (string, error) {
	buf := make([]byte, 16)

	if _, err := rand.Read(buf); err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// BuildAuthorizeURL builds the central SSO authorization URL.
func (c *ssoClientService) BuildAuthorizeURL(
	state, codeChallenge string,
) string {
	q := url.Values{}

	q.Set("response_type", "code")
	q.Set("client_id", c.cfg.ClientID)
	q.Set("redirect_uri", c.cfg.RedirectURI)
	q.Set("scope", c.cfg.Scope)
	q.Set("state", state)
	q.Set("code_challenge", codeChallenge)
	q.Set("code_challenge_method", "S256")

	return c.cfg.AuthorizeURL + "?" + q.Encode()
}

// ExchangeCode exchanges a one-time authorization code for tokens.
// Never cache this operation.
func (c *ssoClientService) ExchangeCode(
	ctx context.Context,
	code, codeVerifier string,
) (*TokenResponse, error) {
	form := url.Values{}

	form.Set("grant_type", "authorization_code")
	form.Set("code", code)
	form.Set("redirect_uri", c.cfg.RedirectURI)
	form.Set("client_id", c.cfg.ClientID)
	form.Set("client_secret", c.cfg.ClientSecret)
	form.Set("code_verifier", codeVerifier)

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.cfg.TokenURL,
		strings.NewReader(form.Encode()),
	)
	if err != nil {
		return nil, err
	}

	req.Header.Set(
		"Content-Type",
		"application/x-www-form-urlencoded",
	)

	res, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("SSO token request: %w", err)
	}
	defer res.Body.Close()

	body, err := io.ReadAll(
		io.LimitReader(res.Body, maxResponseSize),
	)
	if err != nil {
		return nil, fmt.Errorf("read token response: %w", err)
	}

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(
			"token exchange failed (HTTP %d): %s",
			res.StatusCode,
			string(body),
		)
	}

	var token TokenResponse

	if err := json.Unmarshal(body, &token); err != nil {
		return nil, fmt.Errorf("decode token response: %w", err)
	}

	return &token, nil
}

// GetUserInfo retrieves the authenticated user's information.
// User information is not cached here.
func (c *ssoClientService) GetUserInfo(
	ctx context.Context,
	accessToken string,
) (*UserInfo, error) {
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		c.cfg.UserInfoURL,
		nil,
	)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+accessToken)

	res, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("SSO userinfo request: %w", err)
	}
	defer res.Body.Close()

	body, err := io.ReadAll(
		io.LimitReader(res.Body, maxResponseSize),
	)
	if err != nil {
		return nil, fmt.Errorf("read userinfo response: %w", err)
	}

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(
			"userinfo failed (HTTP %d): %s",
			res.StatusCode,
			string(body),
		)
	}

	var info UserInfo

	if err := json.Unmarshal(body, &info); err != nil {
		return nil, fmt.Errorf("decode userinfo response: %w", err)
	}

	return &info, nil
}

// Introspect validates an access token.
//
// Uses a short-lived Redis cache to reduce repeated calls
// to the central SSO server.
func (c *ssoClientService) Introspect(
	ctx context.Context,
	token string,
) (*IntrospectResponse, error) {
	if c.cfg.IntrospectURL == "" {
		return nil, fmt.Errorf("SSO_INTROSPECT_URL is not configured")
	}

	if token == "" {
		return nil, fmt.Errorf("access token is empty")
	}

	// Redis is optional. If unavailable, call SSO directly.
	// if c.cache == nil {
	// 	return c.introspectRemote(ctx, token)
	// }

	// Never put the raw access token in a Redis key.
	tokenHash := sha256.Sum256([]byte(token))

	cacheKey := fmt.Sprintf(
		"sso:introspect:v1:%s:%s",
		c.cfg.ClientID,
		hex.EncodeToString(tokenHash[:]),
	)

	return cache.Remember(
		ctx,
		cacheKey,
		introspectCacheTTL,
		func(ctx context.Context) (*IntrospectResponse, error) {
			return c.introspectRemote(ctx, token)
		},
	)
}

// introspectRemote performs the actual HTTP request.
// This method is called only on a cache miss.
func (c *ssoClientService) introspectRemote(
	ctx context.Context,
	token string,
) (*IntrospectResponse, error) {
	form := url.Values{}

	form.Set("token", token)
	form.Set("client_id", c.cfg.ClientID)
	form.Set("client_secret", c.cfg.ClientSecret)

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.cfg.IntrospectURL,
		strings.NewReader(form.Encode()),
	)
	if err != nil {
		return nil, err
	}

	req.Header.Set(
		"Content-Type",
		"application/x-www-form-urlencoded",
	)

	res, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("SSO introspection request: %w", err)
	}
	defer res.Body.Close()

	body, err := io.ReadAll(
		io.LimitReader(res.Body, maxResponseSize),
	)
	if err != nil {
		return nil, fmt.Errorf("read introspection response: %w", err)
	}

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(
			"introspection failed (HTTP %d): %s",
			res.StatusCode,
			string(body),
		)
	}

	var result IntrospectResponse

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf(
			"decode introspection response: %w",
			err,
		)
	}

	return &result, nil
}
