package secrets

import (
	"context"
	"fmt"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
)

type SecretArnEnv string

const (
	SecretsArnEnvAPIClientSecretArn   SecretArnEnv = "api_client_secret_arn"
	SecretsArnEnvAPIRefreshTokenArn   SecretArnEnv = "api_refresh_token_arn"
	SecretsArnEnvSheetsAPIKeyArn      SecretArnEnv = "sheets_api_key_arn"
	SecretsArnEnvSportsAPIKeyArn      SecretArnEnv = "sports_api_key_arn"
	SecretsArnEnvGoogleAPIClientIDArn SecretArnEnv = "google_api_client_id_arn"
	SecretsArnEnvGooglePlacesArn      SecretArnEnv = "GOOGLE_PLACES_API_KEY_SECRET_ARN"
)

var SecretsArnEnvs = []SecretArnEnv{
	SecretsArnEnvAPIClientSecretArn,
	SecretsArnEnvAPIRefreshTokenArn,
	SecretsArnEnvSheetsAPIKeyArn,
	SecretsArnEnvSportsAPIKeyArn,
	SecretsArnEnvGoogleAPIClientIDArn,
	SecretsArnEnvGooglePlacesArn,
}

func loadSecretsFromEnv(ctx context.Context) (*Secrets, error) {

	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("unable to load SDK config: %v", err)
	}
	svc := secretsmanager.NewFromConfig(cfg)

	res := make(Secrets)
	for _, env := range SecretsArnEnvs {
		arn := os.Getenv(string(env))
		if arn == "" {
			continue
		}

		output, err := svc.GetSecretValue(ctx, &secretsmanager.GetSecretValueInput{
			SecretId: aws.String(arn),
		})
		if err != nil {
			return nil, fmt.Errorf("failed to get secret value for %s: %v", env, err)
		}

		res[env] = *output.SecretString
	}
	return &res, nil
}

type Secrets map[SecretArnEnv]string

var secrets *Secrets = nil

func GetSecrets(ctx context.Context) (*Secrets, error) {
	if secrets == nil {
		var err error
		secrets, err = loadSecretsFromEnv(ctx)
		if err != nil {
			return nil, err
		}
	}
	return secrets, nil
}

func (s *Secrets) Get(key SecretArnEnv) (string, error) {
	secret, ok := (*s)[key]
	if !ok {
		return "", fmt.Errorf("secret %s not found", key)
	}
	return secret, nil
}
