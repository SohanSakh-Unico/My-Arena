package util

import (
	"context"

	"github.com/HowlandMobile/myarena-backend/backend-lambda/secrets"
)

func GetSecretFromEnv(ctx context.Context, env secrets.SecretArnEnv) (string, error) {
	sm, err := secrets.GetSecrets(ctx)
	if err != nil {
		return "", err
	}
	return sm.Get(env)
}
