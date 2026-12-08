package localization

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode/utf8"

	clientsLocalization "github.com/eirhor/gcc-cli/features/clients/localization"
	"github.com/spf13/cobra"
)

var listCulturesCmd = &cobra.Command{
    Use: "list-cultures",
    Short: "List all environments for tenant",
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := clientsLocalization.GetAuthenticatedClient(cmd.Context(), tenantName, envName)
		if err != nil {
			return err
		}

		resp, err := c.CulturesAdminListCulturesWithResponse(cmd.Context(), &clientsLocalization.CulturesAdminListCulturesParams{
			Page: new(int32(1)),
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

		names := []string{"Cultures"}
		for _, culture := range *resp.JSON200.Items {
			names = append(names, *culture.Name)
		}

		width := 0
		for _, n := range names {
			width = max(width, utf8.RuneCountInString(n))
		}

		border := "|" + strings.Repeat("-", width + 2) + "|"
		fmt.Println(border)
		fmt.Printf("| %-*s |\n", width, names[0])
		fmt.Println(border)

		for _, n := range names[1:] {
			fmt.Printf("| %-*s |\n", width, n)
		}

		fmt.Println(border)

		return nil
    },
}

func init() {
	listCulturesCmd.Flags().StringVarP(&tenantName, "tenant", "t", "", "Tenant name")
	listCulturesCmd.MarkFlagRequired("tenant")

	listCulturesCmd.Flags().StringVarP(&envName, "environment", "e", "", "Environment name")
	listCulturesCmd.MarkFlagRequired("environment")

	Cmd.AddCommand(listCulturesCmd)
}
