package sso

// LoginQuery represents query parameters for initiating SSO login.
type LoginQuery struct {
	ReturnTo string `query:"return_to" json:"return_to" example:"/dashboard"`
}

// CallbackQuery represents query parameters returned by the SSO Identity Provider.
type CallbackQuery struct {
	Code             string `query:"code" json:"code" example:"authorization_code"`
	State            string `query:"state" json:"state" example:"random_state"`
	Error            string `query:"error" json:"error" example:"access_denied"`
	ErrorDescription string `query:"error_description" json:"error_description" example:"User denied authorization"`
}

// MeResponse represents the current authenticated user's session.
type MeResponse struct {
	Success       bool         `json:"success" example:"true"`
	Authenticated bool         `json:"authenticated" example:"true"`
	User          *SessionUser `json:"user,omitempty"`
}

// LogoutResponse represents a successful logout operation.
type LogoutResponse struct {
	Success bool `json:"success" example:"true"`
}

// AuthErrorResponse represents an authentication-related error.
type AuthErrorResponse struct {
	Success       bool   `json:"success" example:"false"`
	Authenticated bool   `json:"authenticated,omitempty" example:"false"`
	Error         string `json:"error,omitempty" example:"unauthorized"`
}

// IntrospectResponse represents the result of access token introspection.
type IntrospectResponse struct {
	Active      bool     `json:"active" example:"true"`
	Sub         string   `json:"sub,omitempty" example:"user-uuid"`
	ClientID    string   `json:"client_id,omitempty" example:"fastify-sso-exercise"`
	Email       string   `json:"email,omitempty" example:"user@example.com"`
	Role        string   `json:"role,omitempty" example:"admin"`
	Scope       string   `json:"scope,omitempty" example:"openid profile email"`
	TokenType   string   `json:"token_type,omitempty" example:"Bearer"`
	Exp         int64    `json:"exp,omitempty" example:"1798372800"`
	Iat         int64    `json:"iat,omitempty" example:"1798371900"`
	Permissions []string `json:"permissions,omitempty" example:"users:read,users:write"`
}
