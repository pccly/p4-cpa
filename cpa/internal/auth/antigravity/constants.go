// Package antigravity provides OAuth2 authentication functionality for the Antigravity provider.
package antigravity

import (
	"errors"
	"os"
	"strings"
	"time"

	"github.com/router-for-me/CLIProxyAPI/v8/sdk/auth/antigravityhttp"
)

// OAuth client credentials and configuration
const (
	ClientID     = "1071006060591-tmhssin2h21lcre235vtolojh4g403ep.apps.googleusercontent.com"
	ClientSecret = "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"
	CallbackPort = 51121

	FlexibleAPIScope = "https://www.googleapis.com/auth/flexible-api"

	OAuthClientMetadataKey = "oauth_client"
	OAuthClientConsumer    = "consumer"
	OAuthClientUnified     = "unified"

	AccountTrackHeader   = antigravityhttp.AccountTrackHeader
	AccountTrackConsumer = antigravityhttp.AccountTrackConsumer
	AccountTrackBusiness = antigravityhttp.AccountTrackBusiness
)

var ErrUnifiedOAuthNotConfigured = errors.New("antigravity: Unified OAuth requires ANTIGRAVITY_UNIFIED_CLIENT_ID and ANTIGRAVITY_UNIFIED_CLIENT_SECRET")

func UnifiedOAuthCredentials() (string, string) {
	return strings.TrimSpace(os.Getenv("ANTIGRAVITY_UNIFIED_CLIENT_ID")), strings.TrimSpace(os.Getenv("ANTIGRAVITY_UNIFIED_CLIENT_SECRET"))
}

func UnifiedOAuthConfigured() bool {
	id, secret := UnifiedOAuthCredentials()
	return id != "" && secret != ""
}

func IsUnifiedOAuthMetadata(metadata map[string]any) bool {
	if len(metadata) == 0 {
		return false
	}
	if raw, ok := metadata[OAuthClientMetadataKey].(string); ok {
		switch strings.ToLower(strings.TrimSpace(raw)) {
		case OAuthClientUnified, "enterprise", "gcp":
			return true
		case OAuthClientConsumer, "legacy":
			return false
		}
	}
	if unified, ok := metadata["unified"].(bool); ok && unified {
		return true
	}
	id, _ := UnifiedOAuthCredentials()
	if cid, ok := metadata["client_id"].(string); ok && id != "" && strings.TrimSpace(cid) == id {
		return true
	}
	return false
}

func OAuthClientCredentials(metadata map[string]any) (clientID, clientSecret string) {
	if IsUnifiedOAuthMetadata(metadata) {
		return UnifiedOAuthCredentials()
	}
	return ClientID, ClientSecret
}

// AccountTrackForMetadata returns the X-Aicode-Account-Track header value required
// on Cloud Code v1internal requests for Unified OAuth credentials, or empty string
// for legacy Consumer credentials.
func AccountTrackForMetadata(metadata map[string]any) string {
	if !IsUnifiedOAuthMetadata(metadata) {
		return ""
	}
	if raw, ok := metadata["account_track"].(string); ok {
		switch strings.ToLower(strings.TrimSpace(raw)) {
		case AccountTrackConsumer:
			return AccountTrackConsumer
		case AccountTrackBusiness:
			return AccountTrackBusiness
		}
	}
	return AccountTrackConsumer
}

// UnifiedRefreshScopeForMetadata returns the explicit space-delimited OAuth scope
// parameter to pass on Unified OAuth refresh_token grants (matching agy CLI's
// refreshNamingScopes behavior), or empty string for legacy Consumer credentials.
func UnifiedRefreshScopeForMetadata(metadata map[string]any) string {
	if !IsUnifiedOAuthMetadata(metadata) {
		return ""
	}
	if granted, explicit := metadata["aicode_scope_granted"].(bool); explicit && !granted {
		return strings.Join(UnifiedBusinessScopes, " ")
	}
	if AccountTrackForMetadata(metadata) == AccountTrackBusiness {
		return strings.Join(UnifiedBusinessScopes, " ")
	}
	return strings.Join(Scopes, " ")
}

// HasRequiredAntigravityScopes reports whether scope includes both cloud-platform
// and userinfo.email scopes needed for login discovery and inference.
func HasRequiredAntigravityScopes(scope string) bool {
	var hasCloudPlatform, hasEmail bool
	for _, token := range strings.Fields(scope) {
		switch token {
		case "https://www.googleapis.com/auth/cloud-platform":
			hasCloudPlatform = true
		case "https://www.googleapis.com/auth/userinfo.email":
			hasEmail = true
		}
	}
	return hasCloudPlatform && hasEmail
}

// AICodeScope is the OAuth scope required for downscoped aicode.googleapis.com tokens.
const AICodeScope = "https://www.googleapis.com/auth/aicode"

// AICodeScopeMissingCooldown is the exact 1-hour (3600s) cooldown applied when
// an OAuth /token exchange rejects auth/aicode or returns a non-exact scope,
// matching Antigravity Hub 2.36.0 (CL 1031268331).
const AICodeScopeMissingCooldown = 1 * time.Hour

// UnifiedBusinessScopes defines the 5 core Antigravity OAuth scopes without
// auth/aicode, matching agy CLI's business ScopeSet fallback when an org policy
// refuses auth/aicode.
var UnifiedBusinessScopes = []string{
	"https://www.googleapis.com/auth/cloud-platform",
	"https://www.googleapis.com/auth/userinfo.email",
	"https://www.googleapis.com/auth/userinfo.profile",
	"https://www.googleapis.com/auth/cclog",
	"https://www.googleapis.com/auth/experimentsandconfigs",
}

// Scopes defines the OAuth scopes required for Antigravity authentication
var Scopes = []string{
	"https://www.googleapis.com/auth/cloud-platform",
	"https://www.googleapis.com/auth/userinfo.email",
	"https://www.googleapis.com/auth/userinfo.profile",
	AICodeScope,
	"https://www.googleapis.com/auth/cclog",
	"https://www.googleapis.com/auth/experimentsandconfigs",
}

// OAuth2 endpoints for Google authentication
const (
	TokenEndpoint    = "https://oauth2.googleapis.com/token"
	AuthEndpoint     = "https://accounts.google.com/o/oauth2/v2/auth"
	UserInfoEndpoint = "https://www.googleapis.com/oauth2/v2/userinfo?alt=json"
)

// Antigravity API configuration
const (
	APIEndpoint                     = "https://cloudcode-pa.googleapis.com"
	DailyAPIEndpoint                = "https://daily-cloudcode-pa.googleapis.com"
	DailySandboxAPIEndpoint         = "https://daily-cloudcode-pa.sandbox.googleapis.com"
	APIVersion                      = "v1internal"
	AICodeAPIEndpoint               = "https://aicode.googleapis.com"
	AICodePreprodAPIEndpoint        = "https://preprod-aicode.sandbox.googleapis.com"
	AICodeAPIVersion                = "v1alpha"
	AICodeClaimBankedQuotaResetPath = "/v1alpha:claimBankedQuotaReset"
	BusinessAICodeAPIEndpoint       = "https://businessaicode.googleapis.com"
)
