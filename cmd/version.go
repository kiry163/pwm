package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var Version = "dev"

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print pwm version",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Fprintln(cmd.OutOrStdout(), versionString(Version))
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}

func versionString(version string) string {
	return fmt.Sprintf("pwm %s", version)
}
