package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/josephmsimango98/yew-cli/internal/config"
	"github.com/spf13/cobra"
)

var projectFlag string

var logCmd = &cobra.Command{
	Use:   "log",
	Short: "Manage chronological project logs",
}

var logEntryCmd = &cobra.Command{
	Use:   "entry [message]",
	Short: "Add a new log entry",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		message := args[0]

		company := config.GetDefaultCompany()
		project := config.GetDefaultProject()

		if projectFlag != "" {
			project = projectFlag
		}

		if company == "" || project == "" {
			fmt.Println("Error: DefaultCompany or DefaultProject not set in .yewconfig")
			os.Exit(1)
		}

		// Build path: Company/Project/logs/ProjectName.md
		logDir := filepath.Join(company, project, "logs")
		logFilePath := filepath.Join(logDir, fmt.Sprintf("%s.md", project))

		// Ensure directory exists
		if err := os.MkdirAll(logDir, 0755); err != nil {
			fmt.Println("Error creating log directory:", err)
			os.Exit(1)
		}

		// Open file in append mode
		file, err := os.OpenFile(logFilePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			fmt.Println("Error opening log file:", err)
			os.Exit(1)
		}
		defer file.Close()

		timestamp := time.Now().Format("2006-01-02 15:04") // YYYY-MM-DD HH:MM
		entry := fmt.Sprintf("[%s] %s\n", timestamp, message)

		// Check if file is new or empty to add header
		fileInfo, err := file.Stat()
		if err != nil {
			fmt.Println("Error getting file info:", err)
			os.Exit(1)
		}

		if fileInfo.Size() == 0 {
			_, err = fmt.Fprintf(file, "# Log: %s\n\n", project)
			if err != nil {
				fmt.Println("Error writing log header:", err)
				os.Exit(1)
			}
		}

		_, err = fmt.Fprint(file, entry)
		if err != nil {
			fmt.Println("Error writing log entry:", err)
			os.Exit(1)
		}

		fmt.Printf("Log entry added to: %s\n", logFilePath)
	},
}

func init() {
	logCmd.AddCommand(logEntryCmd)

	logEntryCmd.Flags().StringVarP(&projectFlag, "project", "p", "", "Override default project")
}
