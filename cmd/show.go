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

var showLogsCmd = &cobra.Command{
	Use:   "logs",
	Short: "Show a project's log file",
	Run: func(cmd *cobra.Command, args []string) {
		company := config.GetDefaultCompany()
		project := config.GetDefaultProject()

		if projectFlag != "" {
			project = projectFlag
		}

		if company == "" || project == "" {
			fmt.Println("Error: DefaultCompany or DefaultProject not set in .yewconfig")
			os.Exit(1)
		}

		logFilePath := filepath.Join(company, project, "logs", fmt.Sprintf("%s.md", project))

		content, err := os.ReadFile(logFilePath)
		if err != nil {
			if os.IsNotExist(err) {
				fmt.Printf("Log file not found for project %s\n", project)
			} else {
				fmt.Println("Error reading log file:", err)
			}
			os.Exit(1)
		}

		fmt.Println(string(content))
	},
}

func init() {
	showCmd.AddCommand(showLogsCmd)
	showLogsCmd.Flags().StringVarP(&projectFlag, "project", "p", "", "Override default project")
}
