package environment

import (
	"bufio"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/eirhor/gcc-cli/features/auth"
	"github.com/eirhor/gcc-cli/features/config"
	"github.com/eirhor/gcc-cli/features/secret"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

func isValidUrl(input string) bool {
	u, err := url.Parse(input)

	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

// Base URL's never have a path
func cleanBaseUrl(input string) (string, error) {
	u, err := url.Parse(input)
	if err != nil { return "", err }

	return u.Scheme + "://" + u.Host, nil
}

var addCmd = &cobra.Command{
    Use: "add <name>",
    Short: "Add a new environment to a tenant config",
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]

		cfg, err := config.Get()
		if err != nil { return err }

		tenant, ok := cfg.Tenants[tenantName]

		if !ok { return errors.New("Tenant doesn't exist") }

		if tenant.Environments == nil { tenant.Environments = map[string]config.Environment{}}
		if _, ok := tenant.Environments[name]; ok { return errors.New("Environment already exists") }

		reader := bufio.NewReader(os.Stdin)

		fmt.Println("Enter base url for environment, example: https://api.test.tenant.com")
		fmt.Print("Base URL: ")
		input, err := reader.ReadString('\n')
		if err != nil { return err }

		baseUrl := strings.TrimSpace(input)
		if baseUrl == "" { return errors.New("Base URL is required")}
		if !isValidUrl(baseUrl) { return errors.New("Invalid base URL format")}

		cleanedBaseUrl, err := cleanBaseUrl(baseUrl)
		if err != nil { return err }

		fmt.Println("Enter credentials for a admin account")
		fmt.Print("Username: ")
		input, err = reader.ReadString('\n')
		if err != nil { return err }

		userName := strings.TrimSpace(input)
		if userName == "" { return errors.New("Username is required") }

		fmt.Print("Password: ")
		bytePassword, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Println()
		if err != nil { return err }

		password := strings.TrimSpace(string(bytePassword))
		if password == "" { return errors.New("Password is required") }

		encPassword, err := secret.Encrypt(password, tenantName + "/" + name)
		if err != nil { return err }

		if _, err := auth.LoginFresh(cmd.Context(), tenantName, name, cleanedBaseUrl, userName, password); err != nil {
			return err
		}

		tenant.Environments[name] = config.Environment{
			BaseUrl: cleanedBaseUrl,
			UserName: userName,
			Password: encPassword,
		}

		cfg.Tenants[tenantName] = tenant

		return config.Save(cfg);
    },
}

func init() {
	addCmd.Flags().StringVarP(&tenantName, "tenant", "t", "", "Tenant name")
	addCmd.MarkFlagRequired("tenant")

	Cmd.AddCommand(addCmd)
}
