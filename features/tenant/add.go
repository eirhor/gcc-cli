package tenant

import (
	"fmt"
	"github.com/charmbracelet/huh"
    "github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
    Use: "add",
    Short: "Add a new tenant configuration",
	RunE: func(cmd *cobra.Command, args []string) error {
		var tenantName string
		var environment string
		var tenantBaseUrl string
		var username string
		var password string

		form := huh.NewForm(
			huh.NewGroup(
				huh.NewInput().Title("Tenant name").Value(&tenantName).Description("Used as alias"),
				huh.NewInput().Title("Environment").Value(&environment).Description("Which environment of the tenant is it? example: test / staging / production"),
				huh.NewInput().Title("Tenant base URL").Value(&tenantBaseUrl).Description("Base API url for the tenant, example: https://api.test.mydomain.com"),
			).Title("Tenant information"),
			huh.NewGroup(
				huh.NewInput().Title("Username").Value(&username).Description("Username of the tenant admin account"),
				huh.NewInput().Title("Password").EchoMode(huh.EchoModePassword).Value(&password).Description("Password of the tenant admin account"),
			).Title("User information"),
		)

		if err := form.Run(); err != nil {
			return err;
		}

		fmt.Printf("Login added for %s\n", username)

		return nil
    },
}

func init() {
	Cmd.AddCommand(addCmd)
}
