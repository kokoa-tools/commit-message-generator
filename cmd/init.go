package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/koajs/commit-message-generator/internal/config"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize .commit-generator/ in the current git repository",
	RunE:  runInit,
}

func init() {
	rootCmd.AddCommand(initCmd)
}

func runInit(_ *cobra.Command, _ []string) error {
	dir, err := config.CommitGeneratorDir()
	if err != nil {
		return err
	}

	fmt.Println("Setting up .commit-generator/ for this project.")
	fmt.Println()

	// Check if already initialized
	existingCfg, _ := config.Load()
	if existingCfg != nil {
		fmt.Println("Config already exists. Reinitializing will overwrite it.")
		if !confirm("Continue? [y/N] ") {
			return fmt.Errorf("aborted")
		}
	}

	cfg := &config.Config{}

	// Choose provider
	fmt.Println("Select LLM provider:")
	fmt.Println("  1) claude-cli  — use the `claude` CLI (default)")
	fmt.Println("  2) cli         — use any custom CLI tool (kiro, etc.)")
	fmt.Println("  3) anthropic   — Anthropic API (direct)")
	fmt.Println("  4) openai      — OpenAI API (direct)")
	fmt.Print("Choice [1]: ")

	choice := readLine()
	switch strings.TrimSpace(choice) {
	case "", "1":
		cfg.Provider = config.ProviderClaudeCLI
		cfg.CLICommand = "claude"
		cfg.CLIArgs = []string{"-p"}
		fmt.Printf("Using claude CLI. Checking if `claude` is available... ")
		if isCommandAvailable("claude") {
			fmt.Println("found.")
		} else {
			fmt.Println("NOT found — make sure `claude` is installed and in PATH.")
		}

	case "2":
		cfg.Provider = config.ProviderCLI
		fmt.Print("CLI command (e.g. kiro): ")
		cfg.CLICommand = strings.TrimSpace(readLine())
		fmt.Print("CLI args before prompt (e.g. 'chat' or '-p', leave blank for none): ")
		argsStr := strings.TrimSpace(readLine())
		if argsStr != "" {
			cfg.CLIArgs = strings.Fields(argsStr)
		}

	case "3":
		cfg.Provider = config.ProviderAnthropic
		fmt.Print("Anthropic API key (sk-ant-...): ")
		cfg.APIKey = strings.TrimSpace(readLine())
		fmt.Print("Model [claude-opus-4-6]: ")
		model := strings.TrimSpace(readLine())
		if model == "" {
			model = "claude-opus-4-6"
		}
		cfg.Model = model

	case "4":
		cfg.Provider = config.ProviderOpenAI
		fmt.Print("OpenAI API key (sk-...): ")
		cfg.APIKey = strings.TrimSpace(readLine())
		fmt.Print("Model [gpt-4o]: ")
		model := strings.TrimSpace(readLine())
		if model == "" {
			model = "gpt-4o"
		}
		cfg.Model = model

	default:
		return fmt.Errorf("invalid choice %q", choice)
	}

	// Diff size limits
	fmt.Printf("Max diff size in bytes before warning [%d]: ", config.DefaultMaxDiffBytes)
	maxBytesStr := strings.TrimSpace(readLine())
	if maxBytesStr == "" {
		cfg.MaxDiffBytes = config.DefaultMaxDiffBytes
	} else {
		n := 0
		fmt.Sscanf(maxBytesStr, "%d", &n)
		if n > 0 {
			cfg.MaxDiffBytes = n
		} else {
			cfg.MaxDiffBytes = config.DefaultMaxDiffBytes
		}
	}

	fmt.Printf("Max diff lines before warning [%d]: ", config.DefaultMaxDiffLines)
	maxLinesStr := strings.TrimSpace(readLine())
	if maxLinesStr == "" {
		cfg.MaxDiffLines = config.DefaultMaxDiffLines
	} else {
		n := 0
		fmt.Sscanf(maxLinesStr, "%d", &n)
		if n > 0 {
			cfg.MaxDiffLines = n
		} else {
			cfg.MaxDiffLines = config.DefaultMaxDiffLines
		}
	}

	// Commit message body
	fmt.Println()
	fmt.Print("Generate detailed commit body in addition to the subject line? [Y/n] ")
	bodyAnswer := strings.TrimSpace(strings.ToLower(readLine()))
	cfg.GenerateBody = bodyAnswer == "" || bodyAnswer == "y" || bodyAnswer == "yes"

	if err := config.Save(cfg); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	fmt.Printf("\nConfig saved to %s/config.json\n", dir)

	// Offer to create message-rules.md
	fmt.Println()
	fmt.Print("Create message-rules.md for project-specific commit rules? [Y/n] ")
	if answer := strings.TrimSpace(strings.ToLower(readLine())); answer == "" || answer == "y" || answer == "yes" {
		if err := runRulesInit(); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: could not create rules file: %v\n", err)
		}
	}

	// Add .commit-generator/config.json to .gitignore suggestion
	fmt.Println()
	fmt.Println("Done! You may want to add .commit-generator/config.json to .gitignore")
	fmt.Println("to avoid committing API keys. The message-rules.md is safe to commit.")
	fmt.Println()
	fmt.Println("Run `cmg` to generate your first commit message.")

	return nil
}

func readLine() string {
	scanner := bufio.NewScanner(os.Stdin)
	if scanner.Scan() {
		return scanner.Text()
	}
	return ""
}

func isCommandAvailable(name string) bool {
	paths := os.Getenv("PATH")
	for _, dir := range strings.Split(paths, ":") {
		if _, err := os.Stat(dir + "/" + name); err == nil {
			return true
		}
	}
	return false
}
