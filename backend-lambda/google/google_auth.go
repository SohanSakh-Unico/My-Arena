package google

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/HowlandMobile/myarena-backend/backend-lambda/secrets"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/util"
	"github.com/rs/zerolog/log"
)

const (
	// GoogleOAuthTokenURL is the URL for Google OAuth token endpoint
	GoogleOAuthTokenURL = "https://oauth2.googleapis.com/token"
	// GoogleOAuthAuthURL is the URL for Google OAuth authorization endpoint
	GoogleOAuthAuthURL = "https://accounts.google.com/o/oauth2/auth"
	// GoogleRefreshTokenEnv is the environment variable name for the Google API refresh token secret ARN
	GoogleRefreshTokenEnv = "GOOGLE_API_REFRESH_TOKEN"
	// GoogleClientIDEnv is the environment variable name for the Google API client ID
	GoogleClientIDEnv = "GOOGLE_API_CLIENT_ID"
	// GoogleClientSecretEnv is the environment variable name for the Google API client secret
	GoogleClientSecretEnv = "GOOGLE_API_CLIENT_SECRET"

	OobRedirectUri = "urn:ietf:wg:oauth:2.0:oob"
)

// TokenResponse represents the response from the Google OAuth token endpoint
type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token,omitempty"`
	Scope        string `json:"scope"`
	TokenType    string `json:"token_type"`
}

// GetGoogleOAuthClient returns an HTTP client with Google OAuth authentication
// If a refresh token is available in SSM, it will be used to get an access token
// Otherwise, it will initiate the OAuth flow and automatically capture the authorization code
// using a local HTTP server on a random port
func GetGoogleOAuthClient(ctx context.Context) (*http.Client, error) {
	// Try to get refresh token from SSM
	refreshToken, err := getGoogleRefreshToken(ctx)
	if err == nil && refreshToken != "" {
		// Use refresh token to get access token
		tokenResp, err := getAccessTokenFromRefreshToken(ctx, refreshToken)
		if err != nil {
			return nil, fmt.Errorf("failed to get access token from refresh token: %v", err)
		}

		// Create HTTP client with access token
		return createOAuthClient(tokenResp.AccessToken), nil
	}

	// If no refresh token is available, initiate OAuth flow
	clientID, clientSecret, err := getGoogleOAuthCredentials()
	if err != nil {
		return nil, fmt.Errorf("failed to get Google OAuth credentials: %v", err)
	}

	// Start a local HTTP server to capture the authorization code
	codeChan := make(chan string)
	errorChan := make(chan error)

	// Create a server that listens on a random port
	server := &http.Server{}

	// Create a listener on a random port
	listener, err := net.Listen("tcp", "localhost:0")
	if err != nil {
		return nil, fmt.Errorf("failed to start local server: %v", err)
	}

	// Get the port that was assigned
	port := listener.Addr().(*net.TCPAddr).Port
	redirectURI := fmt.Sprintf("http://localhost:%d", port)

	// Set up a handler to capture the authorization code
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Extract the authorization code from the query parameters
		code := r.URL.Query().Get("code")
		if code == "" {
			errorChan <- fmt.Errorf("no authorization code received")
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte("No authorization code received"))
			return
		}

		// Send the code to the channel
		codeChan <- code

		// Return a success message to the user
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Authorization successful! You can close this window."))
	})

	// Start the server in a goroutine
	go func() {
		if err := server.Serve(listener); err != nil && err != http.ErrServerClosed {
			errorChan <- fmt.Errorf("server error: %v", err)
		}
	}()

	// Ensure the server is closed when we're done
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		server.Shutdown(ctx)
	}()

	// Generate the authorization URL with the redirect URI
	authURL := fmt.Sprintf("%s?client_id=%s&redirect_uri=%s&scope=https://www.googleapis.com/auth/spreadsheets.readonly&response_type=code&access_type=offline&prompt=consent",
		GoogleOAuthAuthURL, clientID, url.QueryEscape(redirectURI))

	// Print instructions for the user
	log.Info().Msgf("Please open the following URL in your browser and authorize the application:\n%s", authURL)
	fmt.Println("Waiting for authorization...")

	// Wait for the authorization code or an error
	var authCode string
	select {
	case authCode = <-codeChan:
		fmt.Println("Authorization code received!")
	case err := <-errorChan:
		return nil, fmt.Errorf("authorization failed: %v", err)
	case <-ctx.Done():
		return nil, fmt.Errorf("authorization timed out")
	}

	// Exchange authorization code for tokens
	tokenResp, err := exchangeAuthCodeForTokens(ctx, authCode, clientID, clientSecret, redirectURI)
	if err != nil {
		return nil, fmt.Errorf("failed to exchange authorization code for tokens: %v", err)
	}

	// Print refresh token for future use
	log.Info().Msgf("GOOGLE_API_REFRESH_TOKEN=%s", tokenResp.RefreshToken)

	// Create HTTP client with access token
	return createOAuthClient(tokenResp.AccessToken), nil
}

// getGoogleRefreshToken retrieves the Google API refresh token from SSM
func getGoogleRefreshToken(ctx context.Context) (string, error) {
	// First check if it's directly in environment variables
	refreshToken := os.Getenv(GoogleRefreshTokenEnv)
	if refreshToken != "" {
		return refreshToken, nil
	}

	// If not, try to get it from SSM
	return util.GetSecretFromEnv(ctx, secrets.SecretsArnEnvAPIRefreshTokenArn)
}

// getGoogleOAuthCredentials retrieves the Google OAuth client ID and client secret
func getGoogleOAuthCredentials() (string, string, error) {
	clientID := os.Getenv(GoogleClientIDEnv)
	var err error
	if clientID == "" {
		clientID, err = util.GetSecretFromEnv(context.Background(), secrets.SecretsArnEnvGoogleAPIClientIDArn)
		if err != nil {
			return "", "", err
		}
	}
	clientSecret := os.Getenv(GoogleClientSecretEnv)
	if clientSecret == "" {
		clientSecret, err = util.GetSecretFromEnv(context.Background(), secrets.SecretsArnEnvAPIClientSecretArn)
		if err != nil {
			return "", "", err
		}
	}

	if clientID == "" || clientSecret == "" {
		return "", "", fmt.Errorf("Google OAuth credentials not found in environment variables")
	}

	return clientID, clientSecret, nil
}

// getAccessTokenFromRefreshToken uses a refresh token to get a new access token
func getAccessTokenFromRefreshToken(ctx context.Context, refreshToken string) (*TokenResponse, error) {
	clientID, clientSecret, err := getGoogleOAuthCredentials()
	if err != nil {
		return nil, err
	}

	// Prepare request body
	data := url.Values{}
	data.Set("client_id", clientID)
	data.Set("client_secret", clientSecret)
	data.Set("refresh_token", refreshToken)
	data.Set("grant_type", "refresh_token")

	// Create request
	req, err := http.NewRequestWithContext(ctx, "POST", GoogleOAuthTokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("error creating token request: %v", err)
	}
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	// Execute request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error executing token request: %v", err)
	}
	defer resp.Body.Close()

	// Check response status
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("Google OAuth token endpoint returned status: %s, body: %s", resp.Status, string(body))
	}

	// Parse response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading token response body: %v", err)
	}

	var tokenResp TokenResponse
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return nil, fmt.Errorf("error parsing token response body: %v", err)
	}

	return &tokenResp, nil
}

// exchangeAuthCodeForTokens exchanges an authorization code for access and refresh tokens
func exchangeAuthCodeForTokens(ctx context.Context, authCode, clientID, clientSecret, redirectURI string) (*TokenResponse, error) {
	// Prepare request body
	data := url.Values{}
	data.Set("client_id", clientID)
	data.Set("client_secret", clientSecret)
	data.Set("code", authCode)
	data.Set("redirect_uri", redirectURI)
	data.Set("grant_type", "authorization_code")

	// Create request
	req, err := http.NewRequestWithContext(ctx, "POST", GoogleOAuthTokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("error creating token request: %v", err)
	}
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	// Execute request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error executing token request: %v", err)
	}
	defer resp.Body.Close()

	// Check response status
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("Google OAuth token endpoint returned status: %s, body: %s", resp.Status, string(body))
	}

	// Parse response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading token response body: %v", err)
	}

	var tokenResp TokenResponse
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return nil, fmt.Errorf("error parsing token response body: %v", err)
	}

	return &tokenResp, nil
}

// createOAuthClient creates an HTTP client with the given access token
func createOAuthClient(accessToken string) *http.Client {
	return &http.Client{
		Transport: &oauth2Transport{
			accessToken: accessToken,
			base:        http.DefaultTransport,
		},
	}
}

// oauth2Transport is an http.RoundTripper that adds OAuth 2.0 authentication to requests
type oauth2Transport struct {
	accessToken string
	base        http.RoundTripper
}

// RoundTrip adds the OAuth 2.0 authorization header to the request
func (t *oauth2Transport) RoundTrip(req *http.Request) (*http.Response, error) {
	// Clone the request to avoid modifying the original
	req2 := req.Clone(req.Context())
	req2.Header.Set("Authorization", "Bearer "+t.accessToken)

	// Use the base transport to execute the request
	return t.base.RoundTrip(req2)
}
