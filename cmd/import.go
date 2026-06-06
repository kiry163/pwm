package cmd

import (
	"fmt"
	"github.com/kiry163/pwm/internal/impexp"
	"os"

	"github.com/spf13/cobra"
)

var importFile string

// importCmd represents the import command
var importCmd = &cobra.Command{
	Use:   "import",
	Short: "Import entries from a CSV file",
	Long: `Import password entries from a CSV file.
The CSV should have the header: site_name,url,username,password,note,created_at`,
	Run: func(cmd *cobra.Command, args []string) {
		if importFile == "" {
			fmt.Println("Please specify a file using --file or -f")
			return
		}

		service, err := newDefaultService()
		if err != nil {
			fmt.Println("Error getting home directory:", err)
			return
		}

		if !service.VaultExists() {
			fmt.Println("No vault found. Please run 'pwm' to initialize one first.")
			return
		}

		password, err := readMasterPassword()
		if err != nil {
			fmt.Println("Error reading password:", err)
			return
		}

		currentEntries, salt, err := service.UnlockVault(password)
		if err != nil {
			fmt.Println("Error unlocking vault:", err)
			return
		}

		f, err := os.Open(importFile)
		if err != nil {
			fmt.Println("Error opening file:", err)
			return
		}
		defer f.Close()

		newEntries, err := impexp.ImportCSV(f)
		if err != nil {
			fmt.Println("Error parsing CSV:", err)
			return
		}

		fmt.Printf("Found %d entries to import.\n", len(newEntries))
		currentEntries = append(currentEntries, newEntries...)

		if err := service.SaveEntries(password, salt, currentEntries); err != nil {
			fmt.Println("Error saving vault:", err)
			return
		}

		fmt.Println("Import successful!")
	},
}

func init() {
	rootCmd.AddCommand(importCmd)
	importCmd.Flags().StringVarP(&importFile, "file", "f", "", "Input CSV file path")
}
