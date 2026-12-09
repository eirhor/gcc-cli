package localization

import (
	"github.com/spf13/cobra"
)

// Used for named arguments
var tenantName string
var envName string
var culture string

// tenantCmd represents the base command when called without any subcommands
var Cmd = &cobra.Command{
	Use:   "localization",
	Short: "A brief description of your application",
	Long: `A longer description that spans multiple lines and likely contains
examples and usage of using your application. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	// Uncomment the following line if your bare application
	// has an action associated with it:
	// Run: func(cmd *cobra.Command, args []string) { },
}
