package llm

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// CLIProvider invokes an external CLI tool (e.g. claude, kiro) to generate messages.
type CLIProvider struct {
	name    string
	command string
	args    []string
}

func NewCLIProvider(name, command string, args []string) *CLIProvider {
	return &CLIProvider{name: name, command: command, args: args}
}

func (p *CLIProvider) Name() string { return p.name }

func (p *CLIProvider) Generate(diff, rules string, generateBody bool) (string, error) {
	prompt := BuildPrompt(diff, rules, generateBody)

	// Build args: configured args + the prompt as the last argument
	args := append(p.args, prompt)

	var stdout, stderr bytes.Buffer
	cmd := exec.Command(p.command, args...)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		errMsg := strings.TrimSpace(stderr.String())
		if errMsg == "" {
			errMsg = err.Error()
		}
		return "", fmt.Errorf("CLI provider %q failed: %s", p.command, errMsg)
	}

	result := strings.TrimSpace(stdout.String())
	if result == "" {
		return "", fmt.Errorf("CLI provider %q returned empty output", p.command)
	}
	return result, nil
}
