package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const (
	DirName        = ".commit-generator"
	ConfigFileName = "config.json"
	RulesFileName  = "message-rules.md"

	DefaultMaxDiffBytes = 50 * 1024 // 50KB
	DefaultMaxDiffLines = 1000
)

type Provider string

const (
	ProviderClaudeCLI  Provider = "claude-cli"
	ProviderCLI        Provider = "cli"
	ProviderOpenAI     Provider = "openai"
	ProviderAnthropic  Provider = "anthropic"
)

type Config struct {
	Provider     Provider `json:"provider"`
	CLICommand   string   `json:"cli_command,omitempty"`
	CLIArgs      []string `json:"cli_args,omitempty"`
	APIKey       string   `json:"api_key,omitempty"`
	Model        string   `json:"model,omitempty"`
	MaxDiffBytes int      `json:"max_diff_bytes,omitempty"`
	MaxDiffLines int      `json:"max_diff_lines,omitempty"`
	GenerateBody bool     `json:"generate_body"`
}

func (c *Config) SetDefaults() {
	if c.MaxDiffBytes == 0 {
		c.MaxDiffBytes = DefaultMaxDiffBytes
	}
	if c.MaxDiffLines == 0 {
		c.MaxDiffLines = DefaultMaxDiffLines
	}
	if c.Provider == ProviderClaudeCLI && c.CLICommand == "" {
		c.CLICommand = "claude"
		c.CLIArgs = []string{"-p"}
	}
}

// FindGitRoot walks up from cwd to find the git root directory.
func FindGitRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return "", errors.New("not inside a git repository")
}

// CommitGeneratorDir returns the .commit-generator path for the current git root.
func CommitGeneratorDir() (string, error) {
	root, err := FindGitRoot()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, DirName), nil
}

// Load reads config from .commit-generator/config.json.
func Load() (*Config, error) {
	dir, err := CommitGeneratorDir()
	if err != nil {
		return nil, err
	}
	path := filepath.Join(dir, ConfigFileName)
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, fmt.Errorf("no config found — run `cmg init` to set up")
	}
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}
	cfg.SetDefaults()
	return &cfg, nil
}

// Save writes config to .commit-generator/config.json.
func Save(cfg *Config) error {
	dir, err := CommitGeneratorDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, ConfigFileName), data, 0600)
}

// LoadRules reads message-rules.md if it exists.
func LoadRules() (string, error) {
	dir, err := CommitGeneratorDir()
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, RulesFileName)
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// RulesPath returns the full path to message-rules.md.
func RulesPath() (string, error) {
	dir, err := CommitGeneratorDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, RulesFileName), nil
}
