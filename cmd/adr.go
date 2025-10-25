package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"
	"time"

	"github.com/josephmsimango98/yew-cli/internal/fileutils"
	"github.com/spf13/cobra"
)

var adrCmd = &cobra.Command{
	Use:   "adr",
	Short: "Manage Architecture Decision Records (ADRs)",
}

var adrNewCmd = &cobra.Command{
	Use:   "new [title]",
	Short: "Create a new ADR",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		title := args[0]

		number, err := fileutils.GetNextADRNumber()
		if err != nil {
			fmt.Println("Error getting next ADR number:", err)
			os.Exit(1)
		}

		slug := fileutils.Slugify(title)
		filename := fmt.Sprintf("%04d-%s.md", number, slug)
		filePath := filepath.Join("adr", filename)

		tmplPath := filepath.Join("internal", "templates", "adr.tmpl")
		tmpl, err := template.ParseFiles(tmplPath)
		if err != nil {
			fmt.Println("Error parsing template:", err)
			os.Exit(1)
		}

		file, err := os.Create(filePath)
		if err != nil {
			fmt.Println("Error creating file:", err)
			os.Exit(1)
		}
		defer file.Close()

		data := struct {
			Number int
			Title  string
			Date   string
		}{
			Number: number,
			Title:  strings.Title(title),
			Date:   time.Now().Format("2006-01-02"),
		}

		if err := tmpl.Execute(file, data); err != nil {
			fmt.Println("Error executing template:", err)
			os.Exit(1)
		}

		fmt.Printf("Created ADR: %s\n", filePath)
	},
}

func init() {
	adrCmd.AddCommand(adrNewCmd)
}
