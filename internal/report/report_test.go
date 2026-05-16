package report

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/c-tonneslan/strata/internal/diff"
	"github.com/c-tonneslan/strata/internal/git"
	"github.com/c-tonneslan/strata/internal/graph"
)

func TestRenderEmbedsData(t *testing.T) {
	mod := "ex.com/proj"
	pkg := &graph.Package{
		ImportPath: "ex.com/proj/foo",
		Imports:    []string{"ex.com/proj/bar"},
		Module: &struct {
			Path string `json:"Path"`
		}{Path: mod},
	}
	bar := &graph.Package{
		ImportPath: "ex.com/proj/bar",
		Module: &struct {
			Path string `json:"Path"`
		}{Path: mod},
	}
	snap := &graph.Snapshot{
		ModulePath: mod,
		Packages:   map[string]*graph.Package{"ex.com/proj/foo": pkg, "ex.com/proj/bar": bar},
	}
	d := diff.Compare(&graph.Snapshot{ModulePath: mod, Packages: map[string]*graph.Package{}}, snap)
	r := &Report{
		RepoPath:  "/tmp/example",
		Module:    mod,
		Generated: time.Now(),
		Snapshots: []Snapshot{{
			Commit:   git.Commit{SHA: "abc1234567890", Subject: "first commit", Date: time.Now()},
			Snapshot: snap,
			Diff:     &d,
			Drift:    1,
		}},
	}
	var buf bytes.Buffer
	if err := Render(&buf, r); err != nil {
		t.Fatal(err)
	}
	body := buf.String()

	for _, want := range []string{
		"ex.com/proj",
		"ex.com/proj/foo",
		"ex.com/proj/bar",
		"first commit",
		"abc1234",
		`"pkg_count":2`,
		`"edge_count":1`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("report missing %q", want)
		}
	}
}
