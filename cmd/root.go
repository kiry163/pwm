package cmd

import (
	"fmt"
	"github.com/kiry163/pwm/internal/ui"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "pwm",
	Short: "A local terminal-based password manager",
	Long: `pwm is a secure, local, terminal-based password manager tool.
It uses strong encryption (Argon2 + AES-GCM) to keep your credentials safe.`,
	Run: func(cmd *cobra.Command, args []string) {
		service, err := newDefaultService()
		if err != nil {
			fmt.Println("Error getting home directory:", err)
			os.Exit(1)
		}

		model := ui.NewAppModel(service)

		p := tea.NewProgram(model, tea.WithAltScreen())
		if _, err := p.Run(); err != nil {
			fmt.Printf("Alas, there's been an error: %v", err)
			os.Exit(1)
		}
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
}
