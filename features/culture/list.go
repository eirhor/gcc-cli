package culture

import (
	"errors"
	"maps"
	"slices"
	"strings"

	clientsLocalization "github.com/eirhor/gcc-cli/features/clients/localization"
	"github.com/eirhor/gcc-cli/features/table"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all cultures for tenant",
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := clientsLocalization.GetAuthenticatedClient(cmd.Context(), tenantName, envName)
		if err != nil {
			return err
		}

		resp, err := c.CulturesAdminListCulturesWithResponse(cmd.Context(), &clientsLocalization.CulturesAdminListCulturesParams{
			Page:     new(int32(1)),
			PageSize: new(int32(10)),
		})

		if err != nil {
			return err
		}

		if resp.StatusCode() >= 300 {
			if resp.ApplicationproblemJSON400 != nil && resp.ApplicationproblemJSON400.Errors != nil {
				keys := slices.Sorted(maps.Keys(*resp.ApplicationproblemJSON400.Errors))
				return errors.New(strings.Join(keys, ", "))
			}
			if resp.StatusCode() == 401 {
				return errors.New("Unauthorized")
			}
			if resp.StatusCode() == 403 {
				return errors.New("Forbidden")
			}

			return errors.New("An unknown error occured, status: " + resp.Status())
		}

		table.Print(cmd.OutOrStdout(), []table.Column[clientsLocalization.ListCulturesResponseCulture]{
			{Header: "Culture", Value: func(c clientsLocalization.ListCulturesResponseCulture) string { return *c.Name }},
		}, *resp.JSON200.Items)

		return nil
	},
}

func init() {
	listCmd.Flags().StringVarP(&tenantName, "tenant", "t", "", "Tenant name")
	listCmd.MarkFlagRequired("tenant")

	listCmd.Flags().StringVarP(&envName, "environment", "e", "", "Environment name")
	listCmd.MarkFlagRequired("environment")

	Cmd.AddCommand(listCmd)
}
