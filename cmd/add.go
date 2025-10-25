package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/josephmsimango98/yew-cli/internal/config"
	"github.com/spf13/cobra"
)

var addCompanyFlag string
var addProjectFlag string
var addDefaultFlag bool

var addCmd = &cobra.Command{
	Use:   "add",
	Short: "Add companies and projects",
	Args:  cobra.RangeArgs(0, 3),
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) > 0 {
			if args[0] == "company" {
				if len(args) < 2 {
					fmt.Println("Usage: yew add company <name> [default]")
					return
				}
				companyName := args[1]
				isDefault := len(args) == 3 && args[2] == "default"
				if err := os.MkdirAll(companyName, 0755); err != nil {
					fmt.Printf("Error creating company directory: %v\n", err)
					return
				}
				if isDefault {
					config.Set("DefaultCompany", companyName)
					fmt.Printf("Company '%s' created and set as default.\n", companyName)
				} else {
					fmt.Printf("Company '%s' created.\n", companyName)
				}
			} else {
				fmt.Println("Usage: yew add company <name> [default] or use flags -c, -p")
			}
		} else {
			if addCompanyFlag != "" && addProjectFlag == "" {
				companyName := addCompanyFlag
				if err := os.MkdirAll(companyName, 0755); err != nil {
					fmt.Printf("Error creating company directory: %v\n", err)
					return
				}
				if addDefaultFlag {
					config.Set("DefaultCompany", companyName)
					fmt.Printf("Company '%s' created and set as default.\n", companyName)
				} else {
					fmt.Printf("Company '%s' created.\n", companyName)
				}
			} else if addProjectFlag != "" {
				projectName := addProjectFlag
				company := config.GetDefaultCompany()
				if addCompanyFlag != "" {
					company = addCompanyFlag
				}
				if company == "" {
					fmt.Println("No company specified. Set default company or use -c <company>")
					return
				}
				dir := filepath.Join(company, projectName)
				if err := os.MkdirAll(dir, 0755); err != nil {
					fmt.Printf("Error creating project directory: %v\n", err)
					return
				}
				if addDefaultFlag {
					config.Set("DefaultProject", projectName)
					fmt.Printf("Project '%s' created in '%s' and set as default.\n", projectName, company)
				} else {
					fmt.Printf("Project '%s' created in '%s'.\n", projectName, company)
				}
			} else {
				fmt.Println("Usage: yew add -c <company> or -p <project>")
			}
		}
	},
}

func init() {
	addCmd.Flags().StringVarP(&addCompanyFlag, "company", "c", "", "Company name or company for project")
	addCmd.Flags().StringVarP(&addProjectFlag, "project", "p", "", "Project name")
	addCmd.Flags().BoolVarP(&addDefaultFlag, "default", "d", false, "Set as default")
}
