package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/zalando/go-keyring"
)

var logoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Log out from claudio",
	Long:  `Clears your local configuration and credentials.`,
	Run:   logout,
}

func logout(cmd *cobra.Command, args []string) {
	viper.Set("provider", "")
	
	err := keyring.Delete("claudio", "api_key")
	if err != nil {
		fmt.Println("Warning: Could not delete API key from keyring:", err)
	}

	err = viper.WriteConfig()
	if err != nil {
		fmt.Println("Error logging out:", err)
		return
	}
	fmt.Println("Logged out successfully.")
}

func init() {
	rootCmd.AddCommand(logoutCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// logoutCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// logoutCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
