package cmd

import (
	"bufio"
	"fmt"
	"github.com/kiry163/pwm/internal/impexp"
	"os"

	"github.com/spf13/cobra"
)

var exportOut string

// exportCmd represents the export command
var exportCmd = &cobra.Command{
	Use:   "export",
	Short: "Export entries to a CSV file",
	Long: `Export your password entries to a CSV file.
WARNING: The exported file will contain your passwords in PLAIN TEXT.`,
	Run: func(cmd *cobra.Command, args []string) {
		service, err := newDefaultService()
		if err != nil {
			fmt.Println("Error getting home directory:", err)
			return
		}

		if !service.VaultExists() {
			fmt.Println("No vault found. Please run 'pwm' to initialize one.")
			return
		}

		password, err := readMasterPassword()
		if err != nil {
			fmt.Println("Error reading password:", err)
			return
		}

		entries, _, err := service.UnlockVault(password)
		if err != nil {
			fmt.Println("Error unlocking vault:", err)
			return
		}

		var out *os.File
		if exportOut == "" {
			out = os.Stdout
		} else {
			// Safety Warning
			fmt.Printf("\033[31;1mWARNING: You are about to export %d passwords to %s in PLAIN TEXT.\033[0m\n", len(entries), exportOut)
			fmt.Print("Are you sure? (y/N): ")
			reader := bufio.NewReader(os.Stdin)
			response, _ := reader.ReadString('\n')
			if response != "y\n" && response != "Y\n" {
				fmt.Println("Export aborted.")
				return
			}

			f, err := createExportFile(exportOut)
			if err != nil {
				fmt.Println("Error creating file:", err)
				return
			}
			defer f.Close()
			out = f
		}

		if err := impexp.ExportCSV(out, entries); err != nil {
			fmt.Println("Error exporting CSV:", err)
			return
		}

		if exportOut != "" {
			fmt.Println("Export successful.")
		}
	},
}

func init() {
	rootCmd.AddCommand(exportCmd)
	exportCmd.Flags().StringVarP(&exportOut, "out", "o", "", "Output CSV file path (default stdout)")
}

func createExportFile(path string) (*os.File, error) {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return nil, err
	}
	if err := f.Chmod(0600); err != nil {
		_ = f.Close()
		return nil, err
	}
	return f, nil
}
