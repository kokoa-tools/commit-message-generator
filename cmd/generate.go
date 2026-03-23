package cmd

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/spf13/cobra"

	"github.com/koajs/commit-message-generator/internal/config"
	"github.com/koajs/commit-message-generator/internal/git"
	"github.com/koajs/commit-message-generator/internal/llm"
)

var (
	flagForce bool
	flagYes   bool
	flagDry   bool
)

var generateCmd = &cobra.Command{
	Use:     "generate",
	Short:   "Generate a commit message from staged changes",
	Aliases: []string{"gen", "g"},
	RunE:    runGenerate,
}

func init() {
	for _, cmd := range []*cobra.Command{generateCmd, rootCmd} {
		cmd.Flags().BoolVarP(&flagForce, "force", "f", false, "skip size warnings and proceed anyway")
		cmd.Flags().BoolVarP(&flagYes, "yes", "y", false, "auto-commit without prompting")
		cmd.Flags().BoolVarP(&flagDry, "dry-run", "d", false, "print generated message only, do not prompt")
	}
	rootCmd.AddCommand(generateCmd)
}

func runGenerate(_ *cobra.Command, _ []string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("%w\nRun `cmg init` to configure this project.", err)
	}

	// Get staged diff
	fmt.Fprintln(os.Stderr, "Analyzing staged changes...")
	diffResult, err := git.GetStagedDiff(cfg.MaxDiffBytes, cfg.MaxDiffLines)
	if err != nil {
		return err
	}

	// Print file list
	fmt.Fprintf(os.Stderr, "Staged files (%d):\n", len(diffResult.Files))
	for _, f := range diffResult.Files {
		fmt.Fprintf(os.Stderr, "  %s\n", f)
	}
	fmt.Fprintf(os.Stderr, "Diff: %d lines, %d bytes\n\n", diffResult.TotalLines, diffResult.TotalBytes)

	// Print warnings
	for _, w := range diffResult.Warnings {
		fmt.Fprintln(os.Stderr, w)
	}
	if len(diffResult.Warnings) > 0 && !flagForce {
		if !confirm("Continue anyway? [y/N] ") {
			return fmt.Errorf("aborted")
		}
		fmt.Fprintln(os.Stderr, "")
	}

	// Run pre-commit hooks before calling the LLM
	fmt.Fprint(os.Stderr, "Running pre-commit hooks... ")
	hookResult, err := git.RunPreCommitHook()
	if err != nil {
		return fmt.Errorf("unexpected error running pre-commit hook: %w", err)
	}
	if !hookResult.Exists {
		fmt.Fprintln(os.Stderr, "none found, skipping.")
	} else if hookResult.Passed {
		fmt.Fprintln(os.Stderr, "passed.")
		if hookResult.Output != "" {
			fmt.Fprintln(os.Stderr, hookResult.Output)
		}
	} else {
		fmt.Fprintln(os.Stderr, "FAILED.\n")
		if hookResult.Output != "" {
			fmt.Fprintln(os.Stderr, hookResult.Output)
		}
		fmt.Fprintln(os.Stderr, "")
		if !flagForce {
			fmt.Fprintln(os.Stderr, "Fix the above issues and re-stage your changes before committing.")
			fmt.Fprintln(os.Stderr, "Use --force to skip this check and generate anyway.")
			os.Exit(1)
		}
		fmt.Fprintln(os.Stderr, "⚠️  Continuing despite hook failure (--force).")
	}
	fmt.Fprintln(os.Stderr, "")

	// Load rules
	rules, err := config.LoadRules()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: could not load message rules: %v\n", err)
	}
	if rules != "" {
		fmt.Fprintln(os.Stderr, "Using project message rules.")
	}

	// Generate
	provider, err := llm.New(cfg)
	if err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "Generating commit message via %s...\n", provider.Name())

	raw, err := provider.Generate(diffResult.Diff, rules, cfg.GenerateBody)
	if err != nil {
		return err
	}

	msg, err := llm.ParseStructuredOutput(raw)
	if err != nil {
		return err
	}
	message := msg.Format()

	// Display the generated message
	fmt.Fprintln(os.Stderr, "\n"+strings.Repeat("─", 60))
	fmt.Println(message)
	fmt.Fprintln(os.Stderr, strings.Repeat("─", 60))

	// --dry-run: just print, exit
	if flagDry {
		return nil
	}

	// --yes: commit immediately without prompting
	if flagYes {
		return doCommit(message)
	}

	// Interactive prompt loop
	return commitPrompt(message)
}

// commitPrompt shows the [Y/e/r/n] menu and handles the user's choice.
func commitPrompt(message string) error {
	for {
		fmt.Fprint(os.Stderr, "\nCommit with this message? [Y]es / [e]dit / [r]egenerate / [n]o: ")
		scanner := bufio.NewScanner(os.Stdin)
		if !scanner.Scan() {
			return nil
		}
		choice := strings.TrimSpace(strings.ToLower(scanner.Text()))

		switch choice {
		case "", "y", "yes":
			return doCommit(message)

		case "e", "edit":
			edited, err := editInEditor(message)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Editor error: %v\n", err)
				continue
			}
			edited = strings.TrimSpace(edited)
			if edited == "" {
				fmt.Fprintln(os.Stderr, "Empty message — aborted.")
				return nil
			}
			fmt.Fprintln(os.Stderr, "\n"+strings.Repeat("─", 60))
			fmt.Println(edited)
			fmt.Fprintln(os.Stderr, strings.Repeat("─", 60))
			message = edited

		case "r", "regen", "regenerate":
			return fmt.Errorf("re-run `cmg` to regenerate")

		case "n", "no", "q", "quit":
			fmt.Fprintln(os.Stderr, "Aborted.")
			return nil

		default:
			fmt.Fprintf(os.Stderr, "Unknown choice %q — use Y, e, r, or n\n", choice)
		}
	}
}

func doCommit(message string) error {
	if err := git.Commit(message); err != nil {
		return fmt.Errorf("git commit failed: %w", err)
	}
	fmt.Fprintln(os.Stderr, "Committed successfully.")
	return nil
}

// editInEditor writes message to a temp file, opens $EDITOR, and returns the edited content.
func editInEditor(message string) (string, error) {
	tmp, err := os.CreateTemp("", "cmg-commit-*.txt")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name())

	if _, err := tmp.WriteString(message); err != nil {
		tmp.Close()
		return "", err
	}
	tmp.Close()

	editor := os.Getenv("EDITOR")
	if editor == "" {
		editor = os.Getenv("VISUAL")
	}
	if editor == "" {
		editor = "vi"
	}

	cmd := exec.Command(editor, tmp.Name())
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return "", err
	}

	data, err := os.ReadFile(tmp.Name())
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func confirm(prompt string) bool {
	fmt.Fprint(os.Stderr, prompt)
	scanner := bufio.NewScanner(os.Stdin)
	if scanner.Scan() {
		answer := strings.TrimSpace(strings.ToLower(scanner.Text()))
		return answer == "y" || answer == "yes"
	}
	return false
}
