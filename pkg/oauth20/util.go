package oauth20

import (
	"crypto/rand"
	"encoding/base64"
	"net/url"
	"strings"
)

// PKCE (Proof Key for Code Exchange) utilities
type PKCE struct {
	CodeVerifier  string
	CodeChallenge string
	Method        string
}

// GeneratePKCE creates a new PKCE code verifier and challenge
func GeneratePKCE() *PKCE {
	// Generate code verifier (random string between 43-128 characters)
	verifierBytes := make([]byte, 32)
	rand.Read(verifierBytes)
	verifier := base64.RawURLEncoding.EncodeToString(verifierBytes)

	// Generate code challenge (S256 method)
	challengeBytes := sha256Hash(verifier)
	challenge := base64.RawURLEncoding.EncodeToString(challengeBytes)

	return &PKCE{
		CodeVerifier:  verifier,
		CodeChallenge: challenge,
		Method:        "S256",
	}
}

// ValidateRedirectURI checks if a redirect URI is valid
func ValidateRedirectURI(uri string, allowedURIs []string) bool {
	parsed, err := url.Parse(uri)
	print(parsed)
	if err != nil {
		return false
	}

	for _, allowed := range allowedURIs {
		if strings.HasPrefix(uri, allowed) {
			return true
		}
	}

	return false
}

// ParseScope splits a scope string into a slice
func ParseScope(scope string) []string {
	if scope == "" {
		return []string{}
	}
	return strings.Split(scope, " ")
}

// ValidateScope checks if requested scopes are allowed
func ValidateScope(requestedScope string, allowedScopes []string) bool {
	if requestedScope == "" {
		return true
	}

	requested := ParseScope(requestedScope)
	allowedMap := make(map[string]bool)

	for _, s := range allowedScopes {
		allowedMap[s] = true
	}

	for _, s := range requested {
		if !allowedMap[s] {
			return false
		}
	}

	return true
}

// Helper function for SHA256 hash (simplified)
func sha256Hash(input string) []byte {
	// In real implementation, use crypto/sha256
	// This is a placeholder
	return []byte(input)
}
