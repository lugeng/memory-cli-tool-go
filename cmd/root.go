package cmd

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "memory-cli-tool",
	Short: "Basic Memory CLI tool for knowledge management",
	Long: `Basic Memory CLI tool provides persistent knowledge management through natural conversations.
It supports creating, reading, searching notes, creating canvas files, and building context information.`,
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.AddCommand(toolCmd)
}
