package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

const (
	DefaultCompany = "MyCompany"
	DefaultProject = "MainProject"
)

// InitConfig reads in config file and ENV variables if set.
func InitConfig() {
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Println("Error finding home directory:", err)
		os.Exit(1)
	}

	configPath := filepath.Join(home)
	viper.AddConfigPath(configPath)
	viper.SetConfigName(".yewconfig")
	viper.SetConfigType("yaml")

	viper.AutomaticEnv() // read in environment variables that match

	// If a config file is found, read it in.
	if err := viper.ReadInConfig(); err != nil {
		// If config file not found, create it
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			fmt.Println("Config file not found, creating default .yewconfig in home directory.")
			viper.Set("DefaultCompany", DefaultCompany)
			viper.Set("DefaultProject", DefaultProject)
			if err := viper.WriteConfigAs(filepath.Join(configPath, ".yewconfig.yaml")); err != nil {
				fmt.Println("Error writing config file:", err)
				os.Exit(1)
			}
		} else {
			// Config file was found but another error was produced
			fmt.Println("Error reading config file:", err)
			os.Exit(1)
		}
	}
}

// GetDefaultCompany returns the default company from the config file.
func GetDefaultCompany() string {
	return viper.GetString("DefaultCompany")
}

// GetDefaultProject returns the default project from the config file.
func GetDefaultProject() string {
	return viper.GetString("DefaultProject")
}

// Set sets a configuration key-value pair.
func Set(key, value string) error {
	viper.Set(key, value)
	return viper.WriteConfig()
}
