package llm

import (
	"fmt"

	"github.com/koajs/commit-message-generator/internal/config"
)

// Provider generates commit messages from a diff and optional rules.
type Provider interface {
	Generate(diff, rules string) (string, error)
	Name() string
}

// New returns the appropriate LLM provider based on config.
func New(cfg *config.Config) (Provider, error) {
	switch cfg.Provider {
	case config.ProviderClaudeCLI:
		cmd := cfg.CLICommand
		if cmd == "" {
			cmd = "claude"
		}
		args := cfg.CLIArgs
		if len(args) == 0 {
			args = []string{"-p"}
		}
		return NewCLIProvider("claude-cli", cmd, args), nil

	case config.ProviderCLI:
		if cfg.CLICommand == "" {
			return nil, fmt.Errorf("cli_command is required for provider 'cli'")
		}
		return NewCLIProvider("cli", cfg.CLICommand, cfg.CLIArgs), nil

	case config.ProviderOpenAI:
		if cfg.APIKey == "" {
			return nil, fmt.Errorf("api_key is required for provider 'openai'")
		}
		model := cfg.Model
		if model == "" {
			model = "gpt-4o"
		}
		return NewOpenAIProvider(cfg.APIKey, model), nil

	case config.ProviderAnthropic:
		if cfg.APIKey == "" {
			return nil, fmt.Errorf("api_key is required for provider 'anthropic'")
		}
		model := cfg.Model
		if model == "" {
			model = "claude-opus-4-6"
		}
		return NewAnthropicProvider(cfg.APIKey, model), nil

	default:
		return nil, fmt.Errorf("unknown provider %q — valid: claude-cli, cli, openai, anthropic", cfg.Provider)
	}
}

// BuildPrompt constructs the prompt sent to the LLM.
func BuildPrompt(diff, rules string) string {
	rulesSection := ""
	if rules != "" {
		rulesSection = fmt.Sprintf(`## Commit Message Rules
Follow these project-specific rules strictly:

%s

`, rules)
	}

	return fmt.Sprintf(`You are an expert developer writing a git commit message.

%s## Task
Analyze the following staged git diff and write a concise, informative commit message.

Guidelines (unless overridden by rules above):
- Use the imperative mood ("Add feature" not "Added feature")
- First line: 50–72 characters max, summary only
- If needed, add a blank line then a body with bullet points explaining what/why
- Do NOT include the diff itself or any explanation outside the commit message
- Output ONLY the commit message, nothing else

## Staged Diff
%s`, rulesSection, diff)
}
