package tenant

import (
	"errors"

	"github.com/eirhor/gcc-cli/features/config"
	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
    Use: "add <name>",
    Short: "Add a new tenant configuration",
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]

		cfg, err := config.Get()
		if err != nil { return err }

		if _, ok := cfg.Tenants[name]; ok { return errors.New("Tenant already exists") }

		cfg.Tenants[name] = config.Tenant{Environments: map[string]config.Environment{}}

		return config.Save(cfg);
    },
}

func init() {
	Cmd.AddCommand(addCmd)
}
