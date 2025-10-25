package cmd

import (
	"fmt"

	"github.com/josephmsimango98/yew-cli/internal/config"
	"github.com/spf13/cobra"
)

var companyFlag string
var projectFlag string
var defaultFlag bool

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage configuration",
}

var configSetCmd = &cobra.Command{
	Use:   "set [key] [value]",
	Short: "Set a configuration key-value pair",
	Args:  cobra.RangeArgs(0, 3),
	Run: func(cmd *cobra.Command, args []string) {
		if companyFlag != "" || projectFlag != "" {
			if companyFlag != "" {
				if !defaultFlag {
					fmt.Println("Error: Use -d to set company as default")
					return
				}
				if err := config.Set("DefaultCompany", companyFlag); err != nil {
					fmt.Printf("Error setting default company: %v\n", err)
					return
				}
				fmt.Printf("Default company set to '%s'.\n", companyFlag)
			}
			if projectFlag != "" {
				if !defaultFlag {
					fmt.Println("Error: Use -d to set project as default")
					return
				}
				if err := config.Set("DefaultProject", projectFlag); err != nil {
					fmt.Printf("Error setting default project: %v\n", err)
					return
				}
				fmt.Printf("Default project set to '%s'.\n", projectFlag)
			}
		} else {
			// args way
			if len(args) < 2 {
				fmt.Println("Usage: yew config set <key> <value> or yew config set company <name> default")
				return
			}
			if args[0] == "company" {
				if len(args) < 3 || args[2] != "default" {
					fmt.Println("Usage: yew config set company <name> default")
					return
				}
				companyName := args[1]
				if err := config.Set("DefaultCompany", companyName); err != nil {
					fmt.Printf("Error setting default company: %v\n", err)
					return
				}
				fmt.Printf("Default company set to '%s'.\n", companyName)
			} else if args[0] == "project" {
				if len(args) < 3 || args[2] != "default" {
					fmt.Println("Usage: yew config set project <name> default")
					return
				}
				projectName := args[1]
				if err := config.Set("DefaultProject", projectName); err != nil {
					fmt.Printf("Error setting default project: %v\n", err)
					return
				}
				fmt.Printf("Default project set to '%s'.\n", projectName)
			} else {
				// old way
				if len(args) != 2 {
					fmt.Println("Usage: yew config set <key> <value>")
					return
				}
				key := args[0]
				value := args[1]
				if err := config.Set(key, value); err != nil {
					fmt.Printf("Error setting configuration: %v\n", err)
					return
				}
				fmt.Printf("Configuration '%s' set to '%s'.\n", key, value)
			}
		}
	},
}

func init() {
	configCmd.AddCommand(configSetCmd)
	configSetCmd.Flags().StringVarP(&companyFlag, "company", "c", "", "Set default company")
	configSetCmd.Flags().StringVarP(&projectFlag, "project", "p", "", "Set default project")
	configSetCmd.Flags().BoolVarP(&defaultFlag, "default", "d", false, "Set as default")
}
