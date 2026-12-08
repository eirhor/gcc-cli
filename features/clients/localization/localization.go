package clientsLocalization

import (
	"context"
	"errors"
	"net/http"

	"github.com/eirhor/gcc-cli/features/auth"
	"github.com/eirhor/gcc-cli/features/config"
)

func GetClientUrl(baseUrl string) string {
	return baseUrl + "/localization"
}

func GetAuthenticatedClient(ctx context.Context, tenantName string, envName string) (*ClientWithResponses, error) {
	env, err := config.GetEnvConfig(tenantName, envName)
	if err != nil {
		return nil, err
	}

	accessToken, err := auth.LoginFromConfig(ctx, tenantName, envName)
	if err != nil {
		return nil, err
	}

	return NewClientWithResponses(GetClientUrl(env.BaseUrl), WithRequestEditorFn(func(ctx context.Context, req *http.Request) error {
		req.Header.Set("Authorization", "Bearer " + accessToken)
		return nil
	}))
}
