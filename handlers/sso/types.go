package sso

const SessionKey = "__auth__"

type TokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int64  `json:"expires_in"`
	Scope       string `json:"scope,omitempty"`
}

type UserInfo struct {
	Sub         string   `json:"sub"`
	Email       string   `json:"email"`
	Name        string   `json:"name"`
	GivenName   string   `json:"given_name,omitempty"`
	FamilyName  string   `json:"family_name,omitempty"`
	Role        string   `json:"role"`
	Permissions []string `json:"permissions"`
	Status      string   `json:"status"`
}

// SessionUser داده‌ای که در session این سامانه نگه می‌داریم
type SessionUser struct {
	ID          string   `json:"id"`
	SSOSubject  string   `json:"sso_subject"`
	Email       string   `json:"email"`
	Name        string   `json:"name"`
	Role        string   `json:"role"`
	Permissions []string `json:"permissions"`
	Status      string   `json:"status"`
}

type SessionData struct {
	User           *SessionUser `json:"user,omitempty"`
	AccessToken    string       `json:"access_token,omitempty"`
	TokenExpiresAt int64        `json:"token_expires_at,omitempty"`

	// Temporary OAuth / SSO flow data.
	SSOState    string `json:"sso_state,omitempty"`
	SSOVerifier string `json:"sso_verifier,omitempty"`
	ReturnTo    string `json:"return_to,omitempty"`
}
