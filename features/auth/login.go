package auth

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	clientsIdentity "github.com/eirhor/gcc-cli/features/clients/identity"
	"github.com/eirhor/gcc-cli/features/config"
	"github.com/eirhor/gcc-cli/features/secret"
)

func LoginFromConfig(ctx context.Context, tenantName string, envName string) (string, error) {
	env, err := config.GetEnvConfig(tenantName, envName)
	if err != nil {
		return "", err
	}

	password, err := secret.Decrypt(env.Password, tenantName + "/" + envName)
	if err != nil { return "", err }

	return Login(ctx, tenantName, envName, env.BaseUrl, env.UserName, password)
}

func Login(ctx context.Context, tenant string, env string, baseUrl string, userName string, password string) (string, error) {
	cachedToken, err := GetCachedToken(tenant, env)
	if err != nil {
		fmt.Println("Failed to load cached token from disk")
		return LoginFresh(ctx, tenant, env, baseUrl, userName, password)
	}

	if cachedToken.IsValid() {
		token, err := secret.Decrypt(cachedToken.AccessToken, tenant + "/" + env)
		if err != nil {
			fmt.Println("Failed to decrypt cached token, getting fresh token")
			return LoginFresh(ctx, tenant, env, baseUrl, userName, password)
		}
		return token, nil
	}

	return LoginFresh(ctx, tenant, env, baseUrl, userName, password)
}

func LoginFresh(ctx context.Context, tenant string, env string, baseUrl string, userName string, password string) (string, error) {
	c, err := clientsIdentity.NewClientWithResponses(clientsIdentity.GetClientUrl(baseUrl))
	if err != nil { return "", err }

	resp, err := c.UsersAdminSignInWithResponse(ctx, nil, clientsIdentity.SignInRequest{
		UserName: &userName,
		Password: &password,
	});
	if err != nil { return "", err }
	if resp.StatusCode() >= 300 {
		if resp.JSON400 != nil && resp.JSON400.Errors != nil {
			keys := slices.Sorted(maps.Keys(*resp.JSON400.Errors))
			return "", errors.New(strings.Join(keys, ", "))
		}
		if (resp.JSON401 != nil) {
			return "", errors.New(*resp.JSON401.Detail)
		}

		return "", errors.New("An unknown error occured, status: " + resp.Status())
	}

	expiresAt := time.Now()
	if resp.JSON200.ExpiresOn != nil {
		expiresAt = expiresAt.Add(time.Duration(*resp.JSON200.ExpiresOn) * time.Second)
	}

	encToken, err := secret.Encrypt(*resp.JSON200.IdToken, tenant + "/" + env)
	if err != nil {
		fmt.Println("Failed to encrypt access token, skipping cache storage")
	} else {
		err = SaveTokenToCache(TokenData{
			AccessToken: encToken,
			ExpiresAt: expiresAt,
		}, tenant, env)
		if err != nil { fmt.Println("Failed to store credentials to local cache") }
	}


	return *resp.JSON200.IdToken, nil
}
