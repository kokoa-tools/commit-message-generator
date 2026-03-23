package git

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

const warningPrefix = "⚠️  "

type DiffResult struct {
	Diff        string
	Files       []string
	TotalBytes  int
	TotalLines  int
	Warnings    []string
}

// GetStagedDiff returns the staged diff along with size metrics and any warnings.
func GetStagedDiff(maxBytes, maxLines int) (*DiffResult, error) {
	// Get list of staged files
	filesOut, err := runGit("diff", "--staged", "--name-only")
	if err != nil {
		return nil, fmt.Errorf("failed to get staged files: %w", err)
	}

	files := parseLines(filesOut)
	if len(files) == 0 {
		return nil, fmt.Errorf("no staged changes found — use `git add` to stage files first")
	}

	// Get the actual diff
	diffOut, err := runGit("diff", "--staged")
	if err != nil {
		return nil, fmt.Errorf("failed to get staged diff: %w", err)
	}

	totalBytes := len(diffOut)
	totalLines := strings.Count(diffOut, "\n")

	var warnings []string
	if maxBytes > 0 && totalBytes > maxBytes {
		warnings = append(warnings, fmt.Sprintf(
			"%sdiff is large (%s) — LLM output quality may be reduced (threshold: %s)",
			warningPrefix, formatBytes(totalBytes), formatBytes(maxBytes),
		))
	}
	if maxLines > 0 && totalLines > maxLines {
		warnings = append(warnings, fmt.Sprintf(
			"%sdiff has many lines (%d) — consider splitting into smaller commits (threshold: %d)",
			warningPrefix, totalLines, maxLines,
		))
	}

	return &DiffResult{
		Diff:       diffOut,
		Files:      files,
		TotalBytes: totalBytes,
		TotalLines: totalLines,
		Warnings:   warnings,
	}, nil
}

func runGit(args ...string) (string, error) {
	var stdout, stderr bytes.Buffer
	cmd := exec.Command("git", args...)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return "", fmt.Errorf("%s", msg)
	}
	return stdout.String(), nil
}

func parseLines(s string) []string {
	var lines []string
	for _, l := range strings.Split(strings.TrimSpace(s), "\n") {
		if l = strings.TrimSpace(l); l != "" {
			lines = append(lines, l)
		}
	}
	return lines
}

// Commit runs `git commit -m <message>`.
func Commit(message string) error {
	_, err := runGit("commit", "-m", message)
	return err
}

func formatBytes(b int) string {
	if b < 1024 {
		return fmt.Sprintf("%dB", b)
	}
	if b < 1024*1024 {
		return fmt.Sprintf("%.1fKB", float64(b)/1024)
	}
	return fmt.Sprintf("%.1fMB", float64(b)/1024/1024)
}
