package diff

import (
	"testing"

	"github.com/c-tonneslan/strata/internal/graph"
)

func newSnapshot(pkgs map[string][]string) *graph.Snapshot {
	s := &graph.Snapshot{ModulePath: "ex.com", Packages: map[string]*graph.Package{}}
	for name, imports := range pkgs {
		s.Packages[name] = &graph.Package{
			ImportPath: name,
			Imports:    imports,
			Module: &struct {
				Path string `json:"Path"`
			}{Path: "ex.com"},
		}
	}
	return s
}

func TestCompareAddRemove(t *testing.T) {
	prev := newSnapshot(map[string][]string{
		"ex.com/a": {"ex.com/b"},
		"ex.com/b": {},
	})
	cur := newSnapshot(map[string][]string{
		"ex.com/a": {"ex.com/c"},
		"ex.com/c": {},
	})
	d := Compare(prev, cur)
	if len(d.PackagesAdded) != 1 || d.PackagesAdded[0] != "ex.com/c" {
		t.Errorf("added pkgs wrong: %v", d.PackagesAdded)
	}
	if len(d.PackagesRemoved) != 1 || d.PackagesRemoved[0] != "ex.com/b" {
		t.Errorf("removed pkgs wrong: %v", d.PackagesRemoved)
	}
	if len(d.EdgesAdded) != 1 || d.EdgesAdded[0] != [2]string{"ex.com/a", "ex.com/c"} {
		t.Errorf("added edges wrong: %v", d.EdgesAdded)
	}
	if len(d.EdgesRemoved) != 1 || d.EdgesRemoved[0] != [2]string{"ex.com/a", "ex.com/b"} {
		t.Errorf("removed edges wrong: %v", d.EdgesRemoved)
	}
}

func TestDriftBounds(t *testing.T) {
	a := newSnapshot(map[string][]string{"ex.com/a": {}})
	b := newSnapshot(map[string][]string{"ex.com/a": {}})
	d := Compare(a, b)
	if got := d.Drift(a, b); got != 0 {
		t.Errorf("identical graphs should drift 0, got %f", got)
	}

	c := newSnapshot(map[string][]string{"ex.com/z": {}})
	d2 := Compare(a, c)
	if got := d2.Drift(a, c); got != 1 {
		t.Errorf("disjoint graphs should drift 1, got %f", got)
	}
}
