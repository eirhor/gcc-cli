package config

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

type Config struct {
	Tenants map[string]Tenant `json:"tenants"`
}

type Tenant struct {
	Environments map[string]Environment `json:"environments"`
}

type Environment struct {
	BaseUrl string `json:"baseUrl"`
	UserName string `json:"userName"`
	Password string `json:"password"`
}

func getConfigPath() (string, error) {
	dir, err := os.UserConfigDir();
	return filepath.Join(dir, "gcc", "config.json"), err
}

func Get() (Config, error) {
	config := Config{Tenants: map[string]Tenant{}}

	configPath, err := getConfigPath()
	if err != nil { return config, err }

	file, err := os.ReadFile(configPath)
	if errors.Is(err, fs.ErrNotExist) { return config, nil }
	if err != nil { return config, err }

	return config, json.Unmarshal(file, &config)
}

func Save(config Config) error {
	configPath, err := getConfigPath()
	if err != nil { return err }

	if err := os.MkdirAll(filepath.Dir(configPath), 0o700); err != nil {
		return err
	}

	data, err := json.MarshalIndent(config, "", "    ")
	if err != nil { return err }

	return os.WriteFile(configPath, data, 0o600)
}

func Remove() error {
	configPath, err := getConfigPath()
	if err != nil { return err }

	return os.Remove(configPath)
}

func GetEnvConfig(tenantName string, envName string) (Environment, error) {
	cfg, err := Get()
	if err != nil {
		return Environment{}, err
	}

	tenant, ok := cfg.Tenants[tenantName]
	if !ok {
		return Environment{}, errors.New("Missing config for tenant")
	}

	env, ok := tenant.Environments[envName]
	if !ok {
		return Environment{}, errors.New("Missing config for environment on tenant")
	}

	return env, nil
}
