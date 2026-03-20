package oauth20

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"
)

// OAuth2Server represents the OAuth 2.0 server
type OAuth2Server struct {
	clients       map[string]*Client
	authCodes     map[string]*AuthCode
	accessTokens  map[string]*AccessToken
	refreshTokens map[string]*RefreshToken
	mu            sync.RWMutex
}

// Client represents an OAuth 2.0 client application
type Client struct {
	ID           string
	Secret       string
	RedirectURIs []string
	Name         string
}

// AuthCode represents an authorization code
type AuthCode struct {
	Code        string
	ClientID    string
	UserID      string
	RedirectURI string
	Scope       string
	ExpiresAt   time.Time
	Used        bool
}

// AccessToken represents an access token
type AccessToken struct {
	Token     string
	ClientID  string
	UserID    string
	Scope     string
	ExpiresAt time.Time
}

// RefreshToken represents a refresh token
type RefreshToken struct {
	Token     string
	ClientID  string
	UserID    string
	Scope     string
	ExpiresAt time.Time
}

// TokenResponse represents the OAuth 2.0 token response
type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token,omitempty"`
	Scope        string `json:"scope,omitempty"`
}

// ErrorResponse represents an OAuth 2.0 error response
type ErrorResponse struct {
	Error            string `json:"error"`
	ErrorDescription string `json:"error_description,omitempty"`
	ErrorURI         string `json:"error_uri,omitempty"`
}

func NewOAuth2Server() *OAuth2Server {
	return &OAuth2Server{
		clients:       make(map[string]*Client),
		authCodes:     make(map[string]*AuthCode),
		accessTokens:  make(map[string]*AccessToken),
		refreshTokens: make(map[string]*RefreshToken),
	}
}

// Generate random string for tokens and codes
func generateRandomString(length int) string {
	b := make([]byte, length)
	rand.Read(b)
	return base64.URLEncoding.EncodeToString(b)
}

// Authorization endpoint handler
func (s *OAuth2Server) HandleAuthorize(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse query parameters
	responseType := r.URL.Query().Get("response_type")
	clientID := r.URL.Query().Get("client_id")
	redirectURI := r.URL.Query().Get("redirect_uri")
	scope := r.URL.Query().Get("scope")
	state := r.URL.Query().Get("state")

	// Validate required parameters
	if responseType != "code" {
		s.sendError(w, redirectURI, "unsupported_response_type", "Response type must be 'code'", state)
		return
	}

	s.mu.RLock()
	client, exists := s.clients[clientID]
	s.mu.RUnlock()

	if !exists {
		s.sendError(w, redirectURI, "invalid_client", "Client not found", state)
		return
	}

	// Validate redirect URI
	validRedirect := false
	for _, uri := range client.RedirectURIs {
		if uri == redirectURI {
			validRedirect = true
			break
		}
	}

	if !validRedirect {
		s.sendError(w, redirectURI, "invalid_request", "Invalid redirect URI", state)
		return
	}

	// In a real implementation, you would show a login/consent page here
	// For this example, we'll auto-approve and generate the code
	userID := "user123" // This would come from authentication

	// Generate authorization code
	authCode := &AuthCode{
		Code:        generateRandomString(32),
		ClientID:    clientID,
		UserID:      userID,
		RedirectURI: redirectURI,
		Scope:       scope,
		ExpiresAt:   time.Now().Add(10 * time.Minute),
	}

	s.mu.Lock()
	s.authCodes[authCode.Code] = authCode
	s.mu.Unlock()

	// Build redirect URL with code
	redirectURL := redirectURI
	if strings.Contains(redirectURL, "?") {
		redirectURL += "&code=" + authCode.Code
	} else {
		redirectURL += "?code=" + authCode.Code
	}

	if state != "" {
		redirectURL += "&state=" + state
	}

	http.Redirect(w, r, redirectURL, http.StatusFound)
}

// Token endpoint handler
func (s *OAuth2Server) HandleToken(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse form data
	if err := r.ParseForm(); err != nil {
		s.sendTokenError(w, "invalid_request", "Failed to parse request")
		return
	}

	grantType := r.Form.Get("grant_type")
	clientID := r.Form.Get("client_id")
	clientSecret := r.Form.Get("client_secret")
	code := r.Form.Get("code")
	redirectURI := r.Form.Get("redirect_uri")
	refreshToken := r.Form.Get("refresh_token")

	// Basic client authentication
	s.mu.RLock()
	client, exists := s.clients[clientID]
	s.mu.RUnlock()

	if !exists || client.Secret != clientSecret {
		s.sendTokenError(w, "invalid_client", "Invalid client credentials")
		return
	}

	switch grantType {
	case "authorization_code":
		s.handleAuthorizationCodeGrant(w, clientID, code, redirectURI)
	case "refresh_token":
		s.handleRefreshTokenGrant(w, clientID, refreshToken)
	default:
		s.sendTokenError(w, "unsupported_grant_type", "Grant type not supported")
	}
}

func (s *OAuth2Server) handleAuthorizationCodeGrant(w http.ResponseWriter, clientID, code, redirectURI string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	authCode, exists := s.authCodes[code]
	if !exists {
		s.sendTokenError(w, "invalid_grant", "Authorization code not found")
		return
	}

	if authCode.Used {
		s.sendTokenError(w, "invalid_grant", "Authorization code already used")
		return
	}

	if authCode.ClientID != clientID {
		s.sendTokenError(w, "invalid_grant", "Authorization code does not match client")
		return
	}

	if authCode.RedirectURI != redirectURI {
		s.sendTokenError(w, "invalid_grant", "Redirect URI mismatch")
		return
	}

	if time.Now().After(authCode.ExpiresAt) {
		s.sendTokenError(w, "invalid_grant", "Authorization code expired")
		return
	}

	// Mark code as used
	authCode.Used = true

	// Generate access token
	accessToken := &AccessToken{
		Token:     generateRandomString(32),
		ClientID:  clientID,
		UserID:    authCode.UserID,
		Scope:     authCode.Scope,
		ExpiresAt: time.Now().Add(1 * time.Hour),
	}

	// Generate refresh token
	refreshToken := &RefreshToken{
		Token:     generateRandomString(32),
		ClientID:  clientID,
		UserID:    authCode.UserID,
		Scope:     authCode.Scope,
		ExpiresAt: time.Now().Add(30 * 24 * time.Hour), // 30 days
	}

	s.accessTokens[accessToken.Token] = accessToken
	s.refreshTokens[refreshToken.Token] = refreshToken

	// Send response
	response := TokenResponse{
		AccessToken:  accessToken.Token,
		TokenType:    "Bearer",
		ExpiresIn:    3600,
		RefreshToken: refreshToken.Token,
		Scope:        authCode.Scope,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

func (s *OAuth2Server) handleRefreshTokenGrant(w http.ResponseWriter, clientID, refreshToken string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	token, exists := s.refreshTokens[refreshToken]
	if !exists {
		s.sendTokenError(w, "invalid_grant", "Refresh token not found")
		return
	}

	if token.ClientID != clientID {
		s.sendTokenError(w, "invalid_grant", "Refresh token does not match client")
		return
	}

	if time.Now().After(token.ExpiresAt) {
		s.sendTokenError(w, "invalid_grant", "Refresh token expired")
		return
	}

	// Generate new access token
	accessToken := &AccessToken{
		Token:     generateRandomString(32),
		ClientID:  clientID,
		UserID:    token.UserID,
		Scope:     token.Scope,
		ExpiresAt: time.Now().Add(1 * time.Hour),
	}

	s.accessTokens[accessToken.Token] = accessToken

	// Send response
	response := TokenResponse{
		AccessToken: accessToken.Token,
		TokenType:   "Bearer",
		ExpiresIn:   3600,
		Scope:       token.Scope,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// Resource endpoint handler (protected API)
func (s *OAuth2Server) HandleResource(w http.ResponseWriter, r *http.Request) {
	auth := r.Header.Get("Authorization")
	if auth == "" {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Extract token from Bearer header
	parts := strings.Split(auth, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		http.Error(w, "Invalid authorization header", http.StatusUnauthorized)
		return
	}

	token := parts[1]

	s.mu.RLock()
	accessToken, exists := s.accessTokens[token]
	s.mu.RUnlock()

	if !exists {
		http.Error(w, "Invalid token", http.StatusUnauthorized)
		return
	}

	if time.Now().After(accessToken.ExpiresAt) {
		http.Error(w, "Token expired", http.StatusUnauthorized)
		return
	}

	// Return protected resource
	response := map[string]interface{}{
		"user_id":  accessToken.UserID,
		"scope":    accessToken.Scope,
		"resource": "This is protected data",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// Helper methods for error responses
func (s *OAuth2Server) sendError(w http.ResponseWriter, redirectURI, err, description, state string) {
	redirectURL := redirectURI
	if strings.Contains(redirectURL, "?") {
		redirectURL += "&error=" + err + "&error_description=" + description
	} else {
		redirectURL += "?error=" + err + "&error_description=" + description
	}

	if state != "" {
		redirectURL += "&state=" + state
	}

	http.Redirect(w, &http.Request{}, redirectURL, http.StatusFound)
}

func (s *OAuth2Server) sendTokenError(w http.ResponseWriter, err, description string) {
	response := ErrorResponse{
		Error:            err,
		ErrorDescription: description,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	json.NewEncoder(w).Encode(response)
}

// Register a client
func (s *OAuth2Server) RegisterClient(client *Client) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.clients[client.ID] = client
}
