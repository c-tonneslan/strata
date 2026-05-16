// Package graph extracts the package import graph of a Go module at a given
// directory. It uses `go list -json -deps ./...` instead of go/packages so it
// works against historical commits where the module dependencies in go.mod
// might be stale or fetched on demand. Bonus: no CGO, no toolchain locking,
// way fewer surprises.
package graph

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"sort"
	"strings"
)

// Snapshot is the import graph of a module at a single commit. Packages are
// keyed by their import path. ModulePath is the parsed module path from go.mod
// so we can filter to first-party packages.
type Snapshot struct {
	ModulePath string
	Packages   map[string]*Package
}

type Package struct {
	ImportPath string   `json:"ImportPath"`
	Imports    []string `json:"Imports"`
	GoFiles    []string `json:"GoFiles"`
	Module     *struct {
		Path string `json:"Path"`
	} `json:"Module"`
	Standard bool `json:"Standard"`
}

// FirstPartyPackages returns just the packages that belong to the same module
// as the snapshot, sorted by import path for stable output.
func (s *Snapshot) FirstPartyPackages() []*Package {
	if s == nil {
		return nil
	}
	var out []*Package
	for _, p := range s.Packages {
		if p.Module != nil && p.Module.Path == s.ModulePath {
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ImportPath < out[j].ImportPath })
	return out
}

// FirstPartyEdges returns (from, to) edges where both endpoints are in the
// same module. Edges to the stdlib or to external deps are dropped.
func (s *Snapshot) FirstPartyEdges() [][2]string {
	if s == nil {
		return nil
	}
	first := map[string]bool{}
	for _, p := range s.FirstPartyPackages() {
		first[p.ImportPath] = true
	}
	var edges [][2]string
	for _, p := range s.FirstPartyPackages() {
		for _, imp := range p.Imports {
			if first[imp] {
				edges = append(edges, [2]string{p.ImportPath, imp})
			}
		}
	}
	sort.Slice(edges, func(i, j int) bool {
		if edges[i][0] != edges[j][0] {
			return edges[i][0] < edges[j][0]
		}
		return edges[i][1] < edges[j][1]
	})
	return edges
}

// Extract runs `go list` against the module rooted at dir and returns a
// Snapshot. The module path is read from the first `go list -m` line. If the
// directory has no go.mod (or `go list` fails for any reason), Extract returns
// a Snapshot with zero packages and no error: callers should treat this as
// "no go code at this commit" and move on.
func Extract(dir string) (*Snapshot, error) {
	modPath, err := modulePath(dir)
	if err != nil {
		// no go.mod or list -m failed; treat as empty snapshot
		return &Snapshot{Packages: map[string]*Package{}}, nil
	}

	cmd := exec.Command("go", "list", "-json", "-deps", "./...")
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		// Try one more time with -e so a single broken package doesn't kill us.
		cmd = exec.Command("go", "list", "-json", "-deps", "-e", "./...")
		cmd.Dir = dir
		stdout.Reset()
		stderr.Reset()
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		if err := cmd.Run(); err != nil {
			return &Snapshot{ModulePath: modPath, Packages: map[string]*Package{}},
				fmt.Errorf("go list: %w: %s", err, stderr.String())
		}
	}

	pkgs, err := parseList(&stdout)
	if err != nil {
		return nil, err
	}
	return &Snapshot{ModulePath: modPath, Packages: pkgs}, nil
}

func parseList(r io.Reader) (map[string]*Package, error) {
	dec := json.NewDecoder(r)
	out := map[string]*Package{}
	for {
		var p Package
		err := dec.Decode(&p)
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("decode go list: %w", err)
		}
		if p.ImportPath == "" || p.Standard {
			continue
		}
		out[p.ImportPath] = &p
	}
	return out, nil
}

func modulePath(dir string) (string, error) {
	cmd := exec.Command("go", "list", "-m", "-f", "{{.Path}}")
	cmd.Dir = dir
	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	if err := cmd.Run(); err != nil {
		return "", err
	}
	return strings.TrimSpace(stdout.String()), nil
}
