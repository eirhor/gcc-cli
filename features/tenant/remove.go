package tenant

import (
	"errors"

	"github.com/eirhor/gcc-cli/features/auth"
	"github.com/eirhor/gcc-cli/features/config"
	"github.com/spf13/cobra"
)

var removeCmd = &cobra.Command{
    Use: "remove <name>",
    Short: "Remove a tenant configuration",
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]

		cfg, err := config.Get()
		if err != nil { return err }

		tenant, ok := cfg.Tenants[name]

		if !ok { return errors.New("Tenant doesn't exists") }

		for env := range tenant.Environments {
			err := auth.RemoveCachedToken(name, env)
			if err != nil { return err }
		}

		delete(cfg.Tenants, name)

		return config.Save(cfg);
    },
}

func init() {
	Cmd.AddCommand(removeCmd)
}
