package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/koajs/commit-message-generator/internal/config"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "View or modify configuration",
	Long: `Manage .commit-generator/config.json settings.

Examples:
  cmg config                          Show current config
  cmg config set provider claude-cli
  cmg config set api_key sk-ant-...
  cmg config set model claude-opus-4-6
  cmg config set max_diff_bytes 102400`,
	RunE: runConfigShow,
}

var configSetCmd = &cobra.Command{
	Use:   "set <key> <value>",
	Short: "Set a config value",
	Args:  cobra.ExactArgs(2),
	RunE:  runConfigSet,
}

func init() {
	configCmd.AddCommand(configSetCmd)
	rootCmd.AddCommand(configCmd)
}

func runConfigShow(_ *cobra.Command, _ []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	// Mask API key for display
	display := *cfg
	if display.APIKey != "" {
		display.APIKey = maskSecret(display.APIKey)
	}

	data, _ := json.MarshalIndent(display, "", "  ")
	fmt.Println(string(data))

	dir, _ := config.CommitGeneratorDir()
	fmt.Fprintf(os.Stderr, "\nConfig file: %s/config.json\n", dir)
	return nil
}

func runConfigSet(_ *cobra.Command, args []string) error {
	key, value := args[0], args[1]

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("%w\nRun `cmg init` first.", err)
	}

	switch strings.ToLower(key) {
	case "provider":
		cfg.Provider = config.Provider(value)
	case "cli_command":
		cfg.CLICommand = value
	case "cli_args":
		cfg.CLIArgs = strings.Fields(value)
	case "api_key":
		cfg.APIKey = value
	case "model":
		cfg.Model = value
	case "max_diff_bytes":
		n := 0
		fmt.Sscanf(value, "%d", &n)
		if n <= 0 {
			return fmt.Errorf("max_diff_bytes must be a positive integer")
		}
		cfg.MaxDiffBytes = n
	case "max_diff_lines":
		n := 0
		fmt.Sscanf(value, "%d", &n)
		if n <= 0 {
			return fmt.Errorf("max_diff_lines must be a positive integer")
		}
		cfg.MaxDiffLines = n
	case "generate_body":
		switch strings.ToLower(value) {
		case "true", "yes", "1":
			cfg.GenerateBody = true
		case "false", "no", "0":
			cfg.GenerateBody = false
		default:
			return fmt.Errorf("generate_body must be true or false")
		}
	default:
		return fmt.Errorf("unknown config key %q — valid keys: provider, cli_command, cli_args, api_key, model, max_diff_bytes, max_diff_lines, generate_body", key)
	}

	if err := config.Save(cfg); err != nil {
		return err
	}
	fmt.Printf("Set %s = %s\n", key, maskIfSecret(key, value))
	return nil
}

func maskSecret(s string) string {
	if len(s) <= 8 {
		return "***"
	}
	return s[:4] + strings.Repeat("*", len(s)-8) + s[len(s)-4:]
}

func maskIfSecret(key, value string) string {
	if key == "api_key" {
		return maskSecret(value)
	}
	return value
}
