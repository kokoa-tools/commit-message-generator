package git

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// HookResult holds the outcome of running a git hook.
type HookResult struct {
	Exists  bool
	Passed  bool
	Output  string
}

// RunPreCommitHook runs .git/hooks/pre-commit if it exists.
// Uses `git hook run` (Git ≥2.29) with fallback to direct execution.
func RunPreCommitHook() (*HookResult, error) {
	root, err := FindGitRoot()
	if err != nil {
		return nil, err
	}

	hookPath := filepath.Join(root, ".git", "hooks", "pre-commit")
	if _, err := os.Stat(hookPath); os.IsNotExist(err) {
		return &HookResult{Exists: false, Passed: true}, nil
	}

	// Try `git hook run` first (Git ≥2.29)
	out, err := runHookViaGit("pre-commit")
	if err == nil {
		return &HookResult{Exists: true, Passed: true, Output: out}, nil
	}

	// If `git hook run` is not available, fall back to direct execution
	out, err = runHookDirect(hookPath, root)
	if err != nil {
		return &HookResult{Exists: true, Passed: false, Output: out}, nil
	}
	return &HookResult{Exists: true, Passed: true, Output: out}, nil
}

func runHookViaGit(hookName string) (string, error) {
	var stdout, stderr bytes.Buffer
	cmd := exec.Command("git", "hook", "run", hookName)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	combined := strings.TrimSpace(stdout.String() + stderr.String())
	return combined, err
}

func runHookDirect(hookPath, workDir string) (string, error) {
	var stdout, stderr bytes.Buffer
	cmd := exec.Command(hookPath)
	cmd.Dir = workDir
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	cmd.Stdin = os.Stdin
	err := cmd.Run()
	combined := strings.TrimSpace(stdout.String() + stderr.String())
	if err != nil {
		return combined, fmt.Errorf("pre-commit hook failed: %w", err)
	}
	return combined, nil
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
	return "", fmt.Errorf("not inside a git repository")
}
