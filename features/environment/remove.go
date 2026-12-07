package environment

import (
	"errors"

	"github.com/eirhor/gcc-cli/features/auth"
	"github.com/eirhor/gcc-cli/features/config"
	"github.com/spf13/cobra"
)

var removeCmd = &cobra.Command{
    Use: "remove <name>",
    Short: "Remove a environment from tenant configuration",
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]

		cfg, err := config.Get()
		if err != nil { return err }

		tenant, ok := cfg.Tenants[tenantName]

		if !ok { return errors.New("Tenant doesn't exists") }
		if tenant.Environments == nil { return errors.New("Tenant has no environments configured") }
		if _, ok := tenant.Environments[name]; !ok { return errors.New("Environment does not exist") }
		if err := auth.RemoveCachedToken(tenantName, name); err != nil { return err }

		delete(tenant.Environments, name)

		cfg.Tenants[tenantName] = tenant

		return config.Save(cfg);
    },
}

func init() {
	removeCmd.Flags().StringVarP(&tenantName, "tenant", "t", "", "Tenant name")
	removeCmd.MarkFlagRequired("tenant")

	Cmd.AddCommand(removeCmd)
}
