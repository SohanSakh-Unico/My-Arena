package sautils

import (
	"context"
	"net/http"
	"os"

	"github.com/HowlandMobile/myarena-backend/backend-lambda/secrets"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/util"
)

const SportsApiKey = "x-apisports-key"

func GetSportsAPIKey() (string, error) {
	apiKey := os.Getenv("SPORTS_API_KEY")
	if apiKey == "" {
		k, err := util.GetSecretFromEnv(context.Background(), secrets.SecretsArnEnvSportsAPIKeyArn)
		if err != nil {
			return "", err
		}
		apiKey = k
	}
	return apiKey, nil
}

func GetSportsAPIKeyRequestEditor() (func(ctx context.Context, req *http.Request) error, error) {
	key, err := GetSportsAPIKey()
	if err != nil {
		return nil, err
	}

	return func(ctx context.Context, req *http.Request) error {
		req.Header.Set(SportsApiKey, key)
		return nil
	}, nil
}
