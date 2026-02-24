package cmd

import (
	"os"

	"github.com/charmbracelet/huh"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var rootCmd = &cobra.Command{
	Use:   "claudio",
	Short: "Claudio CLI Application",
	Long: `Claudio is a powerful CLI application built with Go and Cobra.
It is designed to assist with various development tasks.`,
	Run: func(cmd *cobra.Command, args []string) {
		initConfig()

		for {
			var options []huh.Option[string]

			if IsLoggedIn() {
				options = []huh.Option[string]{
					huh.NewOption("Start Chat", "chat"),
					huh.NewOption("Logout", "logout"),
					huh.NewOption("Exit", "exit"),
				}
			} else {
				options = []huh.Option[string]{
					huh.NewOption("Login", "login"),
					huh.NewOption("Exit", "exit"),
				}
			}

			var selection string
			form := huh.NewForm(
				huh.NewGroup(
					huh.NewSelect[string]().
						Title("Claudio Code").
						Options(options...).
						Value(&selection),
				),
			)

			err := form.Run()
			if err != nil {
				os.Exit(0)
			}

			switch selection {
			case "login":
				loginCmd.Run(cmd, args)
			case "logout":
				logoutCmd.Run(cmd, args)
			case "chat":
				startChat()
			case "exit":
				os.Exit(0)
			}
		}
	},
}

func initConfig() {
	viper.AddConfigPath(".")
	viper.SetConfigName("config")
	viper.SetConfigType("json")
	viper.ReadInConfig()
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(loginCmd)
}


