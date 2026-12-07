package environment

import (
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/eirhor/gcc-cli/features/config"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
    Use: "list",
    Short: "List all environments for tenant",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Get()
		if err != nil { return err }

		tenant, ok := cfg.Tenants[tenantName]
		if !ok { return errors.New("Tenant doesn't exist") }
		if len(tenant.Environments) == 0 { return errors.New("No environments exist in tenant config")}

		for _, name := range slices.Sorted(maps.Keys(tenant.Environments)) {
			fmt.Println(name)
		}

		return nil
    },
}

func init() {
	listCmd.Flags().StringVarP(&tenantName, "tenant", "t", "", "Tenant name")
	listCmd.MarkFlagRequired("tenant")

	Cmd.AddCommand(listCmd)
}
