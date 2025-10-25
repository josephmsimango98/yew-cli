package cmd

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"time"

	"github.com/josephmsimango98/yew-cli/internal/config"
	"github.com/spf13/cobra"
)

var adrCompanyFlag string
var adrProjectFlag string

var adrCmd = &cobra.Command{
	Use:   "adr [title]",
	Short: "Create a new ADR",
	Args:  cobra.RangeArgs(0, 1),
	Run: func(cmd *cobra.Command, args []string) {
		var title string
		if len(args) == 1 {
			title = args[0]
		} else {
			title = promptUser("Title: ")
		}

		// Set defaults if flags provided
		if adrCompanyFlag != "" {
			config.Set("DefaultCompany", adrCompanyFlag)
		}
		if adrProjectFlag != "" {
			config.Set("DefaultProject", adrProjectFlag)
		}

		company := config.GetDefaultCompany()
		if adrCompanyFlag != "" {
			company = adrCompanyFlag
		}

		project := config.GetDefaultProject()
		if adrProjectFlag != "" {
			project = adrProjectFlag
		}

		if company == "" || project == "" {
			fmt.Println("Error: DefaultCompany or DefaultProject not set")
			os.Exit(1)
		}

		// Ensure project directory exists
		projectDir := filepath.Join(company, project)
		if err := os.MkdirAll(projectDir, 0755); err != nil {
			fmt.Println("Error creating project directory:", err)
			os.Exit(1)
		}

		adrFilePath := filepath.Join(projectDir, project+".md")

		// Get next ADR number for this project
		nextNumber, err := getNextADRNumberForProject(adrFilePath)
		if err != nil {
			fmt.Println("Error getting next ADR number:", err)
			os.Exit(1)
		}

		// Prompt for Context and Decision
		context := promptUser("Context: ")
		decision := promptUser("Decision: ")

		// Open file in append mode
		file, err := os.OpenFile(adrFilePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			fmt.Println("Error opening ADR file:", err)
			os.Exit(1)
		}
		defer file.Close()

		// Check if file is new to add header
		fileInfo, err := file.Stat()
		if err != nil {
			fmt.Println("Error getting file info:", err)
			os.Exit(1)
		}

		if fileInfo.Size() == 0 {
			_, err = fmt.Fprintf(file, "# ADRs for %s\n\n", project)
			if err != nil {
				fmt.Println("Error writing header:", err)
				os.Exit(1)
			}
		}

		// Append ADR entry
		entry := fmt.Sprintf("## ADR %02d: %s\nDate: %s - %s\n\n**Context:** %s\n\n**Decision:** %s\n\n---\n\n", 
			nextNumber, title, time.Now().Format("2006-01-02"), time.Now().Format("15:04"), context, decision)
		
		_, err = file.WriteString(entry)
		if err != nil {
			fmt.Println("Error writing ADR entry:", err)
			os.Exit(1)
		}

		fmt.Printf("Added ADR %02d to: %s\n", nextNumber, adrFilePath)
	},
}

func init() {
	adrCmd.Flags().StringVarP(&adrCompanyFlag, "company", "c", "", "Set default company")
	adrCmd.Flags().StringVarP(&adrProjectFlag, "project", "p", "", "Set default project")
}

func promptUser(prompt string) string {
	fmt.Print(prompt)
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	return scanner.Text()
}

func getNextADRNumberForProject(filePath string) (int, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return 1, nil
		}
		return 0, err
	}

	content := string(data)
	re := regexp.MustCompile(`## ADR (\d+):`)
	matches := re.FindAllStringSubmatch(content, -1)

	var numbers []int
	for _, match := range matches {
		if len(match) > 1 {
			num, err := strconv.Atoi(match[1])
			if err == nil {
				numbers = append(numbers, num)
			}
		}
	}

	if len(numbers) == 0 {
		return 1, nil
	}

	sort.Ints(numbers)
	return numbers[len(numbers)-1] + 1, nil
}
