// Package report renders strata's output as a single self-contained HTML
// file. All data is embedded as JSON; the only external dependency is
// Cytoscape.js loaded from a CDN for the force-directed layout.
package report

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"time"

	"github.com/c-tonneslan/strata/internal/diff"
	"github.com/c-tonneslan/strata/internal/git"
	"github.com/c-tonneslan/strata/internal/graph"
)

type Snapshot struct {
	Commit   git.Commit
	Snapshot *graph.Snapshot
	Diff     *diff.Diff
	Drift    float64
}

type Report struct {
	RepoPath  string
	Module    string
	Generated time.Time
	Snapshots []Snapshot
}

type jsCommit struct {
	SHA          string      `json:"sha"`
	ShortSHA     string      `json:"short_sha"`
	Author       string      `json:"author"`
	Date         string      `json:"date"`
	Subject      string      `json:"subject"`
	Packages     []string    `json:"packages"`
	Edges        [][2]string `json:"edges"`
	PkgCount     int         `json:"pkg_count"`
	EdgeCount    int         `json:"edge_count"`
	Drift        float64     `json:"drift"`
	PkgsAdded    []string    `json:"pkgs_added"`
	PkgsRemoved  []string    `json:"pkgs_removed"`
	EdgesAdded   [][2]string `json:"edges_added"`
	EdgesRemoved [][2]string `json:"edges_removed"`
}

//go:embed template.html
var tmpl string

func Render(w io.Writer, r *Report) error {
	commits := make([]jsCommit, 0, len(r.Snapshots))
	for _, s := range r.Snapshots {
		pkgs := s.Snapshot.FirstPartyPackages()
		names := make([]string, 0, len(pkgs))
		for _, p := range pkgs {
			names = append(names, p.ImportPath)
		}
		short := s.Commit.SHA
		if len(short) > 7 {
			short = short[:7]
		}
		jc := jsCommit{
			SHA:       s.Commit.SHA,
			ShortSHA:  short,
			Author:    s.Commit.Author,
			Date:      s.Commit.Date.Format("2006-01-02"),
			Subject:   s.Commit.Subject,
			Packages:  names,
			Edges:     s.Snapshot.FirstPartyEdges(),
			PkgCount:  len(names),
			EdgeCount: len(s.Snapshot.FirstPartyEdges()),
			Drift:     s.Drift,
		}
		if s.Diff != nil {
			jc.PkgsAdded = s.Diff.PackagesAdded
			jc.PkgsRemoved = s.Diff.PackagesRemoved
			jc.EdgesAdded = s.Diff.EdgesAdded
			jc.EdgesRemoved = s.Diff.EdgesRemoved
		}
		commits = append(commits, jc)
	}

	data, err := json.Marshal(commits)
	if err != nil {
		return err
	}

	t, err := template.New("report").Parse(tmpl)
	if err != nil {
		return fmt.Errorf("parse template: %w", err)
	}
	return t.Execute(w, map[string]any{
		"Module":    r.Module,
		"RepoPath":  r.RepoPath,
		"Generated": r.Generated.Format("2006-01-02 15:04 MST"),
		"Count":     len(r.Snapshots),
		"DataJSON":  template.JS(string(data)),
	})
}
