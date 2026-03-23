package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "cmg",
	Short: "cmg — AI-powered commit message generator",
	Long: `cmg generates git commit messages from staged changes using LLM.

Quick start:
  cmg init          Set up .commit-generator/ in your repo
  cmg               Generate a commit message for staged changes
  cmg rules         Manage commit message rules for this project
  cmg config        View or edit configuration`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runGenerate(cmd, args)
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
