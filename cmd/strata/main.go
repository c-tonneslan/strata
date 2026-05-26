package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/c-tonneslan/strata/internal/diff"
	"github.com/c-tonneslan/strata/internal/git"
	"github.com/c-tonneslan/strata/internal/graph"
	"github.com/c-tonneslan/strata/internal/report"
)

func main() {
	samples := flag.Int("samples", 10, "number of commits to sample across history")
	out := flag.String("out", "strata.html", "output HTML report path")
	verbose := flag.Bool("v", false, "verbose progress logging")
	force := flag.Bool("f", false, "overwrite an existing output file")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: strata [flags] <repo-path>")
		fmt.Fprintln(os.Stderr)
		fmt.Fprintln(os.Stderr, "Walks a Go repo's commit history, extracts the package import")
		fmt.Fprintln(os.Stderr, "graph at N sampled commits, and renders a single self-contained")
		fmt.Fprintln(os.Stderr, "HTML report showing how the architecture drifted over time.")
		fmt.Fprintln(os.Stderr)
		fmt.Fprintln(os.Stderr, "flags:")
		flag.PrintDefaults()
	}
	flag.Parse()

	if flag.NArg() < 1 {
		flag.Usage()
		os.Exit(2)
	}
	repoPath, err := filepath.Abs(flag.Arg(0))
	if err != nil {
		die("resolve repo path: %v", err)
	}

	logf := func(format string, args ...any) {
		if *verbose {
			fmt.Fprintf(os.Stderr, format+"\n", args...)
		}
	}

	logf("scanning history of %s", repoPath)
	commits, err := git.Log(repoPath)
	if err != nil {
		die("%v", err)
	}
	if len(commits) == 0 {
		die("no commits found in %s", repoPath)
	}
	logf("found %d commits, sampling %d", len(commits), *samples)

	sampled := git.Sample(commits, *samples)

	worktreeRoot, err := os.MkdirTemp("", "strata-")
	if err != nil {
		die("mkdir tmp: %v", err)
	}
	defer os.RemoveAll(worktreeRoot)

	snapshots := make([]report.Snapshot, 0, len(sampled))
	var prev *graph.Snapshot
	moduleName := ""

	for i, c := range sampled {
		wt := filepath.Join(worktreeRoot, c.SHA[:12])
		logf("[%d/%d] %s %s", i+1, len(sampled), c.SHA[:7], c.Subject)

		if err := git.AddWorktree(repoPath, c.SHA, wt); err != nil {
			logf("  worktree skip: %v", err)
			continue
		}

		snap, err := graph.Extract(wt)
		if err != nil {
			logf("  extract warn: %v", err)
		}
		if snap != nil && snap.ModulePath != "" && moduleName == "" {
			moduleName = snap.ModulePath
		}

		var d *diff.Diff
		drift := 0.0
		if prev != nil && snap != nil {
			diffed := diff.Compare(prev, snap)
			d = &diffed
			drift = d.Drift(prev, snap)
		}

		snapshots = append(snapshots, report.Snapshot{
			Commit:   c,
			Snapshot: snap,
			Diff:     d,
			Drift:    drift,
		})

		prev = snap

		if err := git.RemoveWorktree(repoPath, wt); err != nil {
			logf("  worktree cleanup warn: %v", err)
		}
	}

	if len(snapshots) == 0 {
		die("no usable snapshots produced")
	}

	if !*force {
		if _, err := os.Stat(*out); err == nil {
			die("%s already exists (pass -f to overwrite)", *out)
		}
	}

	r := &report.Report{
		RepoPath:  repoPath,
		Module:    moduleName,
		Generated: time.Now(),
		Snapshots: snapshots,
	}

	f, err := os.Create(*out)
	if err != nil {
		die("create out: %v", err)
	}
	defer f.Close()
	if err := report.Render(f, r); err != nil {
		die("render: %v", err)
	}
	fmt.Fprintf(os.Stderr, "wrote %s (%d snapshots, module %s)\n", *out, len(snapshots), moduleName)
}

func die(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "strata: "+format+"\n", args...)
	os.Exit(1)
}
