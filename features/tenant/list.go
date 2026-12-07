package tenant

import (
	"fmt"
	"maps"
	"slices"

	"github.com/eirhor/gcc-cli/features/config"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
    Use: "list",
    Short: "List all tenants",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Get()
		if err != nil { return err }


		for _, name := range slices.Sorted(maps.Keys(cfg.Tenants)) {
			fmt.Println(name)
		}

		return nil
    },
}

func init() {
	Cmd.AddCommand(listCmd)
}
