package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/josephmsimango98/yew-cli/internal/config"
	"github.com/spf13/cobra"
)

var createCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new company or project",
}

var createCompanyCmd = &cobra.Command{
	Use:   "company [company_name]",
	Short: "Create a new company",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		companyName := args[0]

		// Create company directory
		if err := os.MkdirAll(companyName, 0755); err != nil {
			fmt.Println("Error creating company directory:", err)
			os.Exit(1)
		}

		fmt.Printf("Company '%s' created successfully.\n", companyName)

		// Set as default if -d flag is provided
		if cmd.Flag("default").Value.String() == "true" {
			if err := config.Set("DefaultCompany", companyName); err != nil {
				fmt.Printf("Error setting default company: %v\n", err)
				return
			}
			fmt.Printf("Company '%s' set as default.\n", companyName)
		}
	},
}

var createProjectCmd = &cobra.Command{
	Use:   "project [project_name]",
	Short: "Create a new project",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		projectName := args[0]

		companyName := config.GetDefaultCompany()
		if companyFlag != "" {
			companyName = companyFlag
		}

		if companyName == "" {
			fmt.Println("Error: DefaultCompany not set in .yewconfig and -c flag not provided.")
			os.Exit(1)
		}

		projectPath := filepath.Join(companyName, projectName)

		// Create project directory
		if err := os.MkdirAll(projectPath, 0755); err != nil {
			fmt.Println("Error creating project directory:", err)
			os.Exit(1)
		}

		// Create 'adr' and 'logs' subdirectories
		if err := os.MkdirAll(filepath.Join(projectPath, "adr"), 0755); err != nil {
			fmt.Println("Error creating adr directory:", err)
			os.Exit(1)
		}
		if err := os.MkdirAll(filepath.Join(projectPath, "logs"), 0755); err != nil {
			fmt.Println("Error creating logs directory:", err)
			os.Exit(1)
		}

		fmt.Printf("Project '%s' created successfully in company '%s'.\n", projectName, companyName)
	},
}

func init() {
	createCmd.AddCommand(createCompanyCmd)
	createCmd.AddCommand(createProjectCmd)

	createCompanyCmd.Flags().BoolP("default", "d", false, "Set the new company as the default")
	createProjectCmd.Flags().StringVarP(&companyFlag, "company", "c", "", "Specify the company for the new project")
}
