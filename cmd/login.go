package cmd

import (
	"errors"
	"fmt"

	"github.com/charmbracelet/huh"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/zalando/go-keyring"
)

var loginCmd = &cobra.Command{
	Use:   "login",
	Short: "Authenticates with Claudio Assistant",
	Long:  `Select your supported model and add your API Key.`,
	Run:   login,
}

type Provider struct {
	name  string
	model string
}

var providers = []Provider{
	{
		name:  "gemini",
		model: "gemini-3-pro",
	},
	{
		name:  "ollama",
		model: "llama3.2",
	},
	{
		name:  "ollama-qwen",
		model: "qwen2.5:3b",
	},
}

func IsLoggedIn() bool {
	apiKey, err := keyring.Get("claudio", "api_key")
	if err != nil {
		return false
	}
	return apiKey != "" && viper.GetString("provider") != ""
}

func GetAPIKey() (string, error) {
	return keyring.Get("claudio", "api_key")
}

func login(cmd *cobra.Command, args []string) {
	viper.AddConfigPath(".")
	viper.SetConfigName("config")
	viper.SetConfigType("json")
	var err = viper.ReadInConfig()

	if err != nil {
		var configFileNotFoundError viper.ConfigFileNotFoundError
		if !errors.As(err, &configFileNotFoundError) {
			fmt.Println("Error reading config file:", err)
		}
		err = viper.SafeWriteConfig()
		if err != nil {
			fmt.Println("Error writing config file:", err)
		}
	}

	if IsLoggedIn() {
		fmt.Println("You are already logged in.")
		return
	}

	var provider string
	var apiKey string

	var options []huh.Option[string]
	for _, p := range providers {
		options = append(options, huh.NewOption(p.name, p.name))
	}

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Select your provider").
				Options(options...).
				Value(&provider),
			huh.NewInput().
				Title("Enter your API Key").
				Value(&apiKey).
				EchoMode(huh.EchoModePassword),
		),
	)

	err = form.Run()
	if err != nil {
		fmt.Println("Login cancelled.")
		return
	}

	err = keyring.Set("claudio", "api_key", apiKey)
	if err != nil {
		fmt.Println("Error saving API key:", err)
		return
	}

	// Find selected provider model
	var selectedModel string
	for _, p := range providers {
		if p.name == provider {
			selectedModel = p.model
			break
		}
	}

	viper.Set("provider", provider)
	viper.Set("model", selectedModel)
	viper.Set("apiKey", "") 
	err = viper.WriteConfig()
	if err != nil {
		fmt.Println("Error writing config file:", err)
		return
	}
	fmt.Println("Login successful.")
}