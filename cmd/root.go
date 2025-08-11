/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "SenpaiSays",
	Short: "Gives Anime Quotes",
	Long: `SenpaiSays is a CLI tool that provides random anime quotes.
	It aims to bring a smile to your face with a variety of quotes from your favorite anime characters.
	A fun way to get inspired by the wisdom of anime!
	
	Usage:
	SenpaiSays quote [flags]`,
	// Uncomment the following line if your bare application
	// has an action associated with it:
	Run: info,
}

func info(cmd *cobra.Command, args []string) {
	cmd.Println("SenpaiSays is a CLI tool that provides random anime quotes.")
	cmd.Println("Use 'SenpaiSays quote -r' to get random quotes.")
	cmd.Println("Use 'SenpaiSays quote --help' for more information on available commands and options.")
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	// Here you will define your flags and configuration settings.
	// Cobra supports persistent flags, which, if defined here,
	// will be global for your application.

	// rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.SenpaiSays.yaml)")

	// Cobra also supports local flags, which will only run
	// when this action is called directly.
	rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
