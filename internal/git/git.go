// Package git wraps a small subset of the git CLI. Calling out to the
// binary is way less fragile than vendoring a libgit2 wrapper, and the only
// operations strata needs (log, worktree add/remove, rev-parse) are stable.
package git

import (
	"bytes"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

type Commit struct {
	SHA     string
	Author  string
	Date    time.Time
	Subject string
}

// Log returns the full commit history of a repo in chronological order
// (oldest first). The format is fixed so callers can rely on field order.
func Log(repoPath string) ([]Commit, error) {
	cmd := exec.Command("git", "-C", repoPath, "log", "--reverse",
		"--pretty=format:%H%x09%an%x09%at%x09%s")
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git log: %w", err)
	}
	var commits []Commit
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 4)
		if len(parts) != 4 {
			continue
		}
		ts, _ := strconv.ParseInt(parts[2], 10, 64)
		commits = append(commits, Commit{
			SHA:     parts[0],
			Author:  parts[1],
			Date:    time.Unix(ts, 0),
			Subject: parts[3],
		})
	}
	return commits, nil
}

// Sample picks n commits evenly spaced across the history. For n>=2 the
// first and last commits are always included so the report covers the
// whole timeline; for n==1 just the most recent commit is returned.
func Sample(commits []Commit, n int) []Commit {
	if n <= 0 || len(commits) == 0 {
		return nil
	}
	if n >= len(commits) {
		return commits
	}
	if n == 1 {
		return []Commit{commits[len(commits)-1]}
	}
	out := make([]Commit, 0, n)
	step := float64(len(commits)-1) / float64(n-1)
	for i := 0; i < n; i++ {
		idx := int(float64(i) * step)
		out = append(out, commits[idx])
	}
	return out
}

// AddWorktree creates a temporary detached worktree at path checked out to sha.
func AddWorktree(repoPath, sha, path string) error {
	var stderr bytes.Buffer
	cmd := exec.Command("git", "-C", repoPath, "worktree", "add", "--detach", "--quiet", path, sha)
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("worktree add %s: %w: %s", sha, err, stderr.String())
	}
	return nil
}

// RemoveWorktree force-removes the worktree at path. Returning err here would
// mostly cause cleanup loops to bail out on the first stuck dir; callers log
// and move on.
func RemoveWorktree(repoPath, path string) error {
	var stderr bytes.Buffer
	cmd := exec.Command("git", "-C", repoPath, "worktree", "remove", "--force", path)
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("worktree remove: %w: %s", err, stderr.String())
	}
	return nil
}
