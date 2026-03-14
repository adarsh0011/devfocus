/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>

*/
package cmd

import (
	"os"

	"github.com/spf13/cobra"
)



// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "devfocus",
	Short: "A developer productivity tracker for the terminal",
	Long: `DevFocus is a terminal productivity tracker designed for developers.

Track time spent on coding, learning, or other activities directly
from your terminal and visualize your progress with stats, streaks,
and a GitHub-style heatmap.

Examples:

  devfocus start coding
  devfocus stop
  devfocus quick coding 30
  devfocus stats
  devfocus heatmap
`,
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

	// rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.devfocus.yaml)")

	// Cobra also supports local flags, which will only run
	// when this action is called directly.
}


