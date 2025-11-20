package auth

import (
	"bytes"
	"context"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"os"
	"strings"

	"github.com/golang-jwt/jwt/v5"

	"github.com/rs/zerolog/log"
)

// UserInfo represents the user information
type UserInfo struct {
	UserID           *string `json:"user_id"`
	Username         *string `json:"username"`
	FirstName        *string `json:"first_name"`
	LastName         *string `json:"last_name"`
	Email            *string `json:"email"`
	PhoneNumber      *string `json:"phone_number"`
	OnBoardingStatus *string `json:"onboarding_status"`
	Picture          *string `json:"picture"`
}

// handleHealth handles the health endpoint
// getStringClaim safely extracts a string claim with a default value
func getStringClaim(claims jwt.MapClaims, key string) *string {
	if value, ok := claims[key].(string); ok {
		return &value
	}
	return nil
}

var mockAuth *UserInfo = nil

func SetMockAuth(mock *UserInfo) {
	mockAuth = mock
}

type OAuthUserInfo struct {
	Sub                 string `json:"sub"`
	EmailVerified       string `json:"email_verified"`
	PhoneNumberVerified string `json:"phone_number_verified"`
	PhoneNumber         string `json:"phone_number"`
	GivenName           string `json:"given_name"`
	FamilyName          string `json:"family_name"`
	Email               string `json:"email"`
	Username            string `json:"username"`
}

func makeUserInfoRequest(issuer, accessToken string) (*UserInfo, error) {
	cognitoDomain := os.Getenv("COGNITO_DOMAIN")
	if cognitoDomain == "" {
		return nil, fmt.Errorf("missing COGNITO_DOMAIN environment variable")
	}
	userInfoURL := fmt.Sprintf("https://%s/oauth2/userinfo", cognitoDomain)
	req, err := http.NewRequest("GET", userInfoURL, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating userinfo request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error making userinfo request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("userinfo request failed with status: %d", resp.StatusCode)
	}
	userInfoJson, err := io.ReadAll(resp.Body)
	var userInfo OAuthUserInfo
	if err := json.NewDecoder(bytes.NewReader(userInfoJson)).Decode(&userInfo); err != nil {
		return nil, fmt.Errorf("error decoding userinfo response: %v", err)
	}

	return &UserInfo{
		UserID:      &userInfo.Sub,
		Email:       &userInfo.Email,
		PhoneNumber: &userInfo.PhoneNumber,
		Username:    &userInfo.Username,
		FirstName:   &userInfo.GivenName,
		LastName:    &userInfo.FamilyName,
	}, nil
}

func GetAuthenticatedContext(ctx context.Context, r *http.Request) (context.Context, error) {
	// Add User if we have one
	if ctx == nil {
		ctx = r.Context()
	}
	user, err := GetUserInfo(r)
	if err == nil {
		ctx = context.WithValue(ctx, "user", user)
		return ctx, nil
	}
	return ctx, err
}

func Authenticated(r *http.Request) *http.Request {
	ctx, _ := GetAuthenticatedContext(r.Context(), r)
	return r.WithContext(ctx)
}

func IsAuthenticated(ctx context.Context) bool {
	return ctx.Value("user") != nil
}

func GetAuthenticatedUser(ctx context.Context) *UserInfo {
	if ctx.Value("user") == nil {
		return nil
	}
	return ctx.Value("user").(*UserInfo)
}

func GetARequestuthenticatedContext(r *http.Request) (context.Context, error) {
	return GetAuthenticatedContext(r.Context(), r)
}

func GetUserInfo(r *http.Request) (*UserInfo, error) {
	if mockAuth != nil {
		return mockAuth, nil
	}
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return nil, fmt.Errorf("missing Authorization header")
	}

	tokenString := strings.Replace(authHeader, "Bearer ", "", 1)

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			return nil, fmt.Errorf("failed to parse token claims")
		}

		issuer, ok := claims["iss"].(string)
		if !ok {
			return nil, fmt.Errorf("missing issuer claim")
		}
		url := fmt.Sprintf("%s/.well-known/jwks.json", issuer)
		log.Info().Msgf("Fetching JWKS from URL: %s", url)

		resp, err := http.Get(url)
		if err != nil {
			return nil, fmt.Errorf("error fetching public key: %v", err)
		}
		defer resp.Body.Close()

		var jwks struct {
			Keys []struct {
				Kid string `json:"kid"`
				Kty string `json:"kty"`
				N   string `json:"n"`
				E   string `json:"e"`
				Use string `json:"use"`
			} `json:"keys"`
		}

		if err := json.NewDecoder(resp.Body).Decode(&jwks); err != nil {
			return nil, fmt.Errorf("error parsing JWKS: %v", err)
		}

		kid, ok := token.Header["kid"].(string)
		if !ok {
			return nil, fmt.Errorf("token header missing 'kid' claim")
		}

		var keyFound bool
		var publicKey interface{}
		for _, key := range jwks.Keys {
			if key.Kid == kid && key.Use == "sig" && key.Kty == "RSA" {
				nBytes, err := base64.RawURLEncoding.DecodeString(key.N)
				if err != nil {
					return nil, fmt.Errorf("error decoding key modulus: %v", err)
				}
				eBytes, err := base64.RawURLEncoding.DecodeString(key.E)
				if err != nil {
					return nil, fmt.Errorf("error decoding key exponent: %v", err)
				}

				var e int
				for i := 0; i < len(eBytes); i++ {
					e = e<<8 | int(eBytes[i])
				}

				publicKey = &rsa.PublicKey{
					N: new(big.Int).SetBytes(nBytes),
					E: e,
				}
				keyFound = true
				break
			}
		}

		if !keyFound {
			return nil, fmt.Errorf("unable to find matching key in JWKS")
		}

		return publicKey, nil
	})

	if err != nil {
		return nil, fmt.Errorf("invalid token: %v", err)
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		// Check if this is an access token by looking for typical access token claims
		if _, hasScope := claims["scope"]; hasScope {
			if issuer, ok := claims["iss"].(string); ok {
				return makeUserInfoRequest(issuer, tokenString)
			}
		}

		return &UserInfo{
			UserID:      getStringClaim(claims, "sub"),
			Username:    getStringClaim(claims, "username"),
			FirstName:   getStringClaim(claims, "given_name"),
			LastName:    getStringClaim(claims, "family_name"),
			Email:       getStringClaim(claims, "email"),
			PhoneNumber: getStringClaim(claims, "phone_number"),
		}, nil
	} else {
		return nil, fmt.Errorf("invalid token claims")
	}
}
