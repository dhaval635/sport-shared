package oauth

import (
    "context"
    "encoding/json"
    "fmt"
    "net/http"
    "time"

    "golang.org/x/oauth2"
    "golang.org/x/oauth2/facebook"
    "golang.org/x/oauth2/github"
    "golang.org/x/oauth2/google"
)

type OAuthProvider struct {
	Config *oauth2.Config
	Name   string
}

type OAuthUserInfo struct {
	ID       string `json:"id"`
	Email    string `json:"email"`
	Name     string `json:"name"`
	Avatar   string `json:"avatar_url"`
	Provider string `json:"provider"`
}

type OAuthManager struct {
	Providers map[string]*OAuthProvider
}

// NewOAuthManager creates a new OAuth manager
func NewOAuthManager(clientID, clientSecret, redirectURL string) *OAuthManager {
	providers := make(map[string]*OAuthProvider)

	// Google OAuth
	providers["google"] = &OAuthProvider{
		Config: &oauth2.Config{
			ClientID:     clientID,
			ClientSecret: clientSecret,
			RedirectURL:  redirectURL + "/google/callback",
			Scopes: []string{
				"https://www.googleapis.com/auth/userinfo.email",
				"https://www.googleapis.com/auth/userinfo.profile",
			},
			Endpoint: google.Endpoint,
		},
		Name: "google",
	}

	// Facebook OAuth
	providers["facebook"] = &OAuthProvider{
		Config: &oauth2.Config{
			ClientID:     clientID,
			ClientSecret: clientSecret,
			RedirectURL:  redirectURL + "/facebook/callback",
			Scopes: []string{
				"email",
				"public_profile",
			},
			Endpoint: facebook.Endpoint,
		},
		Name: "facebook",
	}

	// GitHub OAuth
	providers["github"] = &OAuthProvider{
		Config: &oauth2.Config{
			ClientID:     clientID,
			ClientSecret: clientSecret,
			RedirectURL:  redirectURL + "/github/callback",
			Scopes: []string{
				"user:email",
				"read:user",
			},
			Endpoint: github.Endpoint,
		},
		Name: "github",
	}

	return &OAuthManager{
		Providers: providers,
	}
}

// GetAuthURL returns the authorization URL for the specified provider
func (om *OAuthManager) GetAuthURL(provider string, state string) (string, error) {
	p, exists := om.Providers[provider]
	if !exists {
		return "", fmt.Errorf("unsupported OAuth provider: %s", provider)
	}

	return p.Config.AuthCodeURL(state, oauth2.AccessTypeOffline), nil
}

// ExchangeCode exchanges authorization code for access token
func (om *OAuthManager) ExchangeCode(provider string, code string) (*oauth2.Token, error) {
	p, exists := om.Providers[provider]
	if !exists {
		return nil, fmt.Errorf("unsupported OAuth provider: %s", provider)
	}

	ctx := context.Background()
	token, err := p.Config.Exchange(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("failed to exchange code for token: %v", err)
	}

	return token, nil
}

// GetUserInfo retrieves user information from the OAuth provider
func (om *OAuthManager) GetUserInfo(provider string, token *oauth2.Token) (*OAuthUserInfo, error) {
	p, exists := om.Providers[provider]
	if !exists {
		return nil, fmt.Errorf("unsupported OAuth provider: %s", provider)
	}

	ctx := context.Background()
	client := p.Config.Client(ctx, token)

	var userInfo *OAuthUserInfo
	var err error

	switch provider {
	case "google":
		userInfo, err = om.getGoogleUserInfo(client)
	case "facebook":
		userInfo, err = om.getFacebookUserInfo(client)
	case "github":
		userInfo, err = om.getGitHubUserInfo(client)
	default:
		return nil, fmt.Errorf("unsupported OAuth provider: %s", provider)
	}

	if err != nil {
		return nil, err
	}

	userInfo.Provider = provider
	return userInfo, nil
}

// getGoogleUserInfo retrieves user info from Google
func (om *OAuthManager) getGoogleUserInfo(client *http.Client) (*OAuthUserInfo, error) {
	resp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get user info from Google: %s", resp.Status)
	}

	var userInfo struct {
		ID      string `json:"id"`
		Email   string `json:"email"`
		Name    string `json:"name"`
		Picture string `json:"picture"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&userInfo); err != nil {
		return nil, err
	}

	return &OAuthUserInfo{
		ID:     userInfo.ID,
		Email:  userInfo.Email,
		Name:   userInfo.Name,
		Avatar: userInfo.Picture,
	}, nil
}

// getFacebookUserInfo retrieves user info from Facebook
func (om *OAuthManager) getFacebookUserInfo(client *http.Client) (*OAuthUserInfo, error) {
	resp, err := client.Get("https://graph.facebook.com/me?fields=id,name,email,picture")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get user info from Facebook: %s", resp.Status)
	}

	var userInfo struct {
		ID      string `json:"id"`
		Email   string `json:"email"`
		Name    string `json:"name"`
		Picture struct {
			Data struct {
				URL string `json:"url"`
			} `json:"data"`
		} `json:"picture"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&userInfo); err != nil {
		return nil, err
	}

	return &OAuthUserInfo{
		ID:     userInfo.ID,
		Email:  userInfo.Email,
		Name:   userInfo.Name,
		Avatar: userInfo.Picture.Data.URL,
	}, nil
}

// getGitHubUserInfo retrieves user info from GitHub
func (om *OAuthManager) getGitHubUserInfo(client *http.Client) (*OAuthUserInfo, error) {
	resp, err := client.Get("https://api.github.com/user")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get user info from GitHub: %s", resp.Status)
	}

	var userInfo struct {
		ID        int    `json:"id"`
		Email     string `json:"email"`
		Name      string `json:"name"`
		AvatarURL string `json:"avatar_url"`
		Login     string `json:"login"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&userInfo); err != nil {
		return nil, err
	}

	// If email is not public, get it from email endpoint
	if userInfo.Email == "" {
		emailResp, err := client.Get("https://api.github.com/user/emails")
		if err == nil {
			defer emailResp.Body.Close()
			if emailResp.StatusCode == http.StatusOK {
				var emails []struct {
					Email   string `json:"email"`
					Primary bool   `json:"primary"`
				}
				if err := json.NewDecoder(emailResp.Body).Decode(&emails); err == nil {
					for _, email := range emails {
						if email.Primary {
							userInfo.Email = email.Email
							break
						}
					}
				}
			}
		}
	}

	// Use login as name if name is empty
	if userInfo.Name == "" {
		userInfo.Name = userInfo.Login
	}

	return &OAuthUserInfo{
		ID:     fmt.Sprintf("%d", userInfo.ID),
		Email:  userInfo.Email,
		Name:   userInfo.Name,
		Avatar: userInfo.AvatarURL,
	}, nil
}

// CreateOrUpdateOAuthAccount creates or updates OAuth account
// Account is a generic DTO that each microservice can map to its domain model.
type Account struct {
    Provider     string     `json:"provider"`
    ProviderID   string     `json:"provider_id"`
    Email        string     `json:"email"`
    Name         string     `json:"name"`
    AvatarURL    string     `json:"avatar_url"`
    AccessToken  string     `json:"access_token"`
    RefreshToken string     `json:"refresh_token"`
    ExpiresAt    *time.Time `json:"expires_at,omitempty"`
}

// BuildAccount builds a generic account payload from OAuth info and token.
func (om *OAuthManager) BuildAccount(userInfo *OAuthUserInfo, token *oauth2.Token) *Account {
    accessToken := ""
    refreshToken := ""
    var expiresAt *time.Time

    if token != nil {
        if token.AccessToken != "" {
            accessToken = token.AccessToken
        }
        if token.RefreshToken != "" {
            refreshToken = token.RefreshToken
        }
        if !token.Expiry.IsZero() {
            expiresAt = &token.Expiry
        }
    }

    return &Account{
        Provider:     userInfo.Provider,
        ProviderID:   userInfo.ID,
        Email:        userInfo.Email,
        Name:         userInfo.Name,
        AvatarURL:    userInfo.Avatar,
        AccessToken:  accessToken,
        RefreshToken: refreshToken,
        ExpiresAt:    expiresAt,
    }
}

// ValidateState validates OAuth state parameter
func ValidateState(state string) bool {
	// Implement state validation logic
	// For now, just check if state is not empty and has reasonable length
	return len(state) > 0 && len(state) < 100
}

// GenerateState generates a secure state parameter
func GenerateState() string {
	// Implement secure state generation
	// For now, return a simple UUID-like string
	return fmt.Sprintf("state_%d", time.Now().UnixNano())
}
