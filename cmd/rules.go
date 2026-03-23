package cmd

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/spf13/cobra"

	"github.com/koajs/commit-message-generator/internal/config"
)

var rulesCmd = &cobra.Command{
	Use:   "rules",
	Short: "Manage project-specific commit message rules",
	Long: `Manage .commit-generator/message-rules.md.

Examples:
  cmg rules          Show current rules
  cmg rules init     Create rules file interactively
  cmg rules edit     Open rules in $EDITOR`,
	RunE: runRulesShow,
}

var rulesInitCmd = &cobra.Command{
	Use:   "init",
	Short: "Create message-rules.md with guided prompts",
	RunE: func(_ *cobra.Command, _ []string) error {
		return runRulesInit()
	},
}

var rulesEditCmd = &cobra.Command{
	Use:   "edit",
	Short: "Open message-rules.md in $EDITOR",
	RunE:  runRulesEdit,
}

func init() {
	rulesCmd.AddCommand(rulesInitCmd)
	rulesCmd.AddCommand(rulesEditCmd)
	rootCmd.AddCommand(rulesCmd)
}

func runRulesShow(_ *cobra.Command, _ []string) error {
	rules, err := config.LoadRules()
	if err != nil {
		return err
	}
	if rules == "" {
		path, _ := config.RulesPath()
		fmt.Printf("No message rules found. Create one with `cmg rules init`\n(expected at: %s)\n", path)
		return nil
	}
	fmt.Println(rules)
	return nil
}

func runRulesInit() error {
	dir, err := config.CommitGeneratorDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}

	path, _ := config.RulesPath()

	// Check if already exists
	if _, err := os.Stat(path); err == nil {
		fmt.Printf("message-rules.md already exists at %s\n", path)
		if !confirm("Overwrite? [y/N] ") {
			return nil
		}
	}

	fmt.Println("Creating message-rules.md...")
	fmt.Println("Answer the following questions (press Enter to skip):")
	fmt.Println()

	fmt.Print("Commit message format (e.g. 'feat: description', 'type(scope): msg'): ")
	format := readLine()

	fmt.Print("Allowed types/prefixes (e.g. feat, fix, docs, chore): ")
	types := readLine()

	fmt.Print("Max subject line length [72]: ")
	maxLen := readLine()
	if maxLen == "" {
		maxLen = "72"
	}

	fmt.Print("Use emoji in commit messages? [y/N]: ")
	emoji := readLine()

	fmt.Print("Language for commit messages (e.g. English, Korean): ")
	lang := readLine()
	if lang == "" {
		lang = "English"
	}

	fmt.Print("Any additional rules or examples (free text): ")
	extra := readLine()

	content := buildRulesFile(format, types, maxLen, emoji, lang, extra)
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write rules file: %w", err)
	}

	fmt.Printf("Created %s\n", path)
	fmt.Println("You can edit this file anytime with `cmg rules edit` or directly.")
	return nil
}

func runRulesEdit(_ *cobra.Command, _ []string) error {
	path, err := config.RulesPath()
	if err != nil {
		return err
	}

	// Ensure file exists
	if _, err := os.Stat(path); os.IsNotExist(err) {
		fmt.Println("message-rules.md does not exist yet.")
		if !confirm("Create it now? [y/N] ") {
			return nil
		}
		if err := runRulesInit(); err != nil {
			return err
		}
	}

	editor := os.Getenv("EDITOR")
	if editor == "" {
		editor = os.Getenv("VISUAL")
	}
	if editor == "" {
		editor = "vi"
	}

	cmd := exec.Command(editor, path)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func buildRulesFile(format, types, maxLen, emoji, lang, extra string) string {
	content := "# Commit Message Rules\n\n"
	content += "These rules are enforced by the AI when generating commit messages for this project.\n\n"

	if format != "" {
		content += "## Format\n\n"
		content += format + "\n\n"
	}

	if types != "" {
		content += "## Allowed Types\n\n"
		content += types + "\n\n"
	}

	content += "## Subject Line\n\n"
	content += fmt.Sprintf("- Maximum %s characters\n", maxLen)
	content += "- Use imperative mood (\"Add\" not \"Added\")\n"
	content += "- Do not end with a period\n\n"

	if emoji == "y" || emoji == "yes" {
		content += "## Emoji\n\nInclude a relevant emoji at the start of the commit message.\n\n"
	}

	content += "## Language\n\n"
	content += fmt.Sprintf("Write commit messages in %s.\n\n", lang)

	if extra != "" {
		content += "## Additional Rules\n\n"
		content += extra + "\n\n"
	}

	content += "## Examples\n\n"
	content += "```\n"
	content += "feat: add user authentication\n"
	content += "fix: resolve null pointer in payment service\n"
	content += "docs: update API reference for v2 endpoints\n"
	content += "```\n"

	return content
}
