package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/josephmsimango98/yew-cli/internal/config"
	"github.com/spf13/cobra"
)

var showCmd = &cobra.Command{
	Use:   "show",
	Short: "Show various project-related information",
}

var showAdrsCmd = &cobra.Command{
	Use:   "adrs",
	Short: "Show a project's ADR file",
	Run: func(cmd *cobra.Command, args []string) {
		company := config.GetDefaultCompany()
		project := config.GetDefaultProject()

		if projectFlag != "" {
			project = projectFlag
		}

		if companyFlag != "" {
			company = companyFlag
		}

		if company == "" || project == "" {
			fmt.Println("Error: DefaultCompany or DefaultProject not set")
			os.Exit(1)
		}

		adrFilePath := filepath.Join(company, project, project+".md")

		content, err := os.ReadFile(adrFilePath)
		if err != nil {
			if os.IsNotExist(err) {
				fmt.Printf("ADR file not found for project %s\n", project)
			} else {
				fmt.Println("Error reading ADR file:", err)
			}
			os.Exit(1)
		}

		fmt.Println(string(content))
	},
}

func init() {
	showCmd.AddCommand(showAdrsCmd)
	showAdrsCmd.Flags().StringVarP(&projectFlag, "project", "p", "", "Override default project")
	showAdrsCmd.Flags().StringVarP(&companyFlag, "company", "c", "", "Override default company")
}
