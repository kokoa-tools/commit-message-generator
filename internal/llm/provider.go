package llm

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/koajs/commit-message-generator/internal/config"
)

// Provider generates commit messages from a diff and optional rules.
type Provider interface {
	Generate(diff, rules string, generateBody bool) (string, error)
	Name() string
}

// CommitMessage is the structured output from the LLM.
type CommitMessage struct {
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

// Format returns the final git commit message string.
func (c *CommitMessage) Format() string {
	subject := strings.TrimSpace(c.Subject)
	body := strings.TrimSpace(c.Body)
	if body == "" {
		return subject
	}
	return subject + "\n\n" + body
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

// BuildPrompt constructs the structured JSON prompt sent to the LLM.
func BuildPrompt(diff, rules string, generateBody bool) string {
	rulesSection := ""
	if rules != "" {
		rulesSection = fmt.Sprintf("## Commit Message Rules\nFollow these project-specific rules strictly:\n\n%s\n\n", rules)
	}

	bodyInstruction := ""
	if generateBody {
		bodyInstruction = `- "body": multi-line explanation with bullet points (what changed and why). Use "\\n" for newlines.`
	} else {
		bodyInstruction = `- "body": empty string ""`
	}

	return fmt.Sprintf(`You are an expert developer writing a git commit message.

%s## Task
Analyze the following staged git diff and produce a commit message.

%s## Output Format
Respond with ONLY a valid JSON object — no markdown, no code fences, no explanation:

{
  "subject": "imperative summary, 50-72 chars max",
  "body": "..."
}

Field rules:
- "subject": single line, imperative mood ("Add" not "Added"), no trailing period
%s

## Staged Diff
%s`, rulesSection, rulesSection, bodyInstruction, diff)
}

// ParseStructuredOutput extracts CommitMessage from LLM JSON output.
// Handles JSON wrapped in markdown code fences or with surrounding text.
func ParseStructuredOutput(raw string) (*CommitMessage, error) {
	raw = strings.TrimSpace(raw)

	// Strip markdown code fences if present (```json ... ``` or ``` ... ```)
	fenceRe := regexp.MustCompile("(?s)```(?:json)?\\s*(\\{.*?\\})\\s*```")
	if m := fenceRe.FindStringSubmatch(raw); len(m) > 1 {
		raw = strings.TrimSpace(m[1])
	}

	// Extract the first JSON object if there's surrounding text
	braceRe := regexp.MustCompile(`(?s)\{.*\}`)
	if m := braceRe.FindString(raw); m != "" {
		raw = m
	}

	var msg CommitMessage
	if err := json.Unmarshal([]byte(raw), &msg); err != nil {
		return nil, fmt.Errorf("LLM did not return valid JSON: %w\n\nRaw output:\n%s", err, raw)
	}
	if strings.TrimSpace(msg.Subject) == "" {
		return nil, fmt.Errorf("LLM returned empty subject in JSON\n\nRaw output:\n%s", raw)
	}
	return &msg, nil
}
