package auth

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

type TokenData struct {
	AccessToken string `json:"access_token"`
	ExpiresAt time.Time `json:"expires_at"`
}

func (token TokenData) IsValid() bool {
	return token.AccessToken != "" && time.Now().Before(token.ExpiresAt.Add(-30*time.Second))
}

func getTokenCacheFilePath(tenant string, env string) (string, error) {
	dir, err := os.UserConfigDir();
	return filepath.Join(dir, "gcc", "cache", tenant, env + ".json"), err
}

func GetCachedToken(tenant string, env string) (TokenData, error) {
	token := TokenData{}

	cacheFilePath, err := getTokenCacheFilePath(tenant, env)
	if err != nil { return token, err }

	file, err := os.ReadFile(cacheFilePath)
	if (errors.Is(err, fs.ErrNotExist)) { return token, nil }
	if err != nil { return token, err}

	return token, json.Unmarshal(file, &token)
}

func SaveTokenToCache(token TokenData, tenant string, env string) error {
	cacheFilePath, err := getTokenCacheFilePath(tenant, env)
	if err != nil { return err }

	if err := os.MkdirAll(filepath.Dir(cacheFilePath), 0o700); err != nil {
		return err
	}

	data, err := json.MarshalIndent(token, "", "    ")
	if err != nil { return err }

	return os.WriteFile(cacheFilePath, data, 0o600)
}

func RemoveCachedToken(tenant string, env string) error {
	cacheFilePath, err := getTokenCacheFilePath(tenant, env)
	if err != nil { return err }

	if err := os.Remove(cacheFilePath); err != nil && !errors.Is(err, os.ErrNotExist) { return err }
	return nil
}
