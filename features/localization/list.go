package localization

import (
	"context"
	"errors"
	"maps"
	"slices"
	"strings"

	clientsLocalization "github.com/eirhor/gcc-cli/features/clients/localization"
	"github.com/eirhor/gcc-cli/features/table"
	"github.com/spf13/cobra"
)

const pageSize int32 = 300

var categoryName string

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List localizations for tenant",
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := clientsLocalization.GetAuthenticatedClient(cmd.Context(), tenantName, envName)
		if err != nil {
			return err
		}

		localizations := []clientsLocalization.LocalizationResponse{}

		for page := 1; ; page++ {
			batch, err := getBatch(cmd.Context(), c, page)
			if err != nil {
				return err
			}

			if len(*batch.Items) == 0 {
				break
			}

			for _, localization := range *batch.Items {
				localizations = append(localizations, localization)
			}

			if len(localizations) >= int(*batch.TotalCount) {
				break
			}
		}

		table.Print(cmd.OutOrStdout(), []table.Column[clientsLocalization.LocalizationResponse]{
			{Header: "Category", Value: func(c clientsLocalization.LocalizationResponse) string { return *c.Category }},
			{Header: "Key", Value: func(c clientsLocalization.LocalizationResponse) string { return *c.Key }},
			{Header: "Value", MaxWidth: 50, Value: func(c clientsLocalization.LocalizationResponse) string { return *c.Value }},
		}, localizations)

		return nil
	},
}

func getBatch(ctx context.Context, c *clientsLocalization.ClientWithResponses, page int) (clientsLocalization.ListLocalizationsResponse, error) {
	var category *string
	if categoryName != "" {
		category = &categoryName
	}

	resp, err := c.LocalizationsAdminListLocalizationsWithResponse(ctx, culture, &clientsLocalization.LocalizationsAdminListLocalizationsParams{
		Page:     new(int32(page)),
		PageSize: new(pageSize),
		Category: category,
	})

	if err != nil {
		return clientsLocalization.ListLocalizationsResponse{}, err
	}

	if resp.StatusCode() >= 300 {
		if resp.ApplicationproblemJSON400 != nil && resp.ApplicationproblemJSON400.Errors != nil {
			keys := slices.Sorted(maps.Keys(*resp.ApplicationproblemJSON400.Errors))
			return clientsLocalization.ListLocalizationsResponse{}, errors.New(strings.Join(keys, ", "))
		}
		if resp.StatusCode() == 401 {
			return clientsLocalization.ListLocalizationsResponse{}, errors.New("Unauthorized")
		}
		if resp.StatusCode() == 403 {
			return clientsLocalization.ListLocalizationsResponse{}, errors.New("Forbidden")
		}

		return clientsLocalization.ListLocalizationsResponse{}, errors.New("An unknown error occured, status: " + resp.Status())
	}

	return *resp.JSON200, nil
}

func init() {
	listCmd.Flags().StringVarP(&tenantName, "tenant", "t", "", "Tenant name")
	listCmd.MarkFlagRequired("tenant")

	listCmd.Flags().StringVarP(&envName, "environment", "e", "", "Environment name")
	listCmd.MarkFlagRequired("environment")

	listCmd.Flags().StringVarP(&culture, "culture", "c", "", "Culture code")
	listCmd.MarkFlagRequired("culture")

	listCmd.Flags().StringVar(&categoryName, "category", "", "Filter by category name")

	Cmd.AddCommand(listCmd)
}
