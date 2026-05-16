// Package diff computes structural diffs between two import-graph snapshots.
// Output is what you'd put in a changelog: which packages were born, which
// died, which edges appeared, which severed.
package diff

import (
	"sort"

	"github.com/c-tonneslan/strata/internal/graph"
)

type Diff struct {
	PackagesAdded   []string
	PackagesRemoved []string
	EdgesAdded      [][2]string
	EdgesRemoved    [][2]string
}

// Drift is a single 0-1 score summarizing how much the graph changed. It's the
// symmetric difference of nodes-plus-edges over their union. 0 means identical
// graph, 1 means a complete swap. Cheap and tells the right story for a
// timeline visualization.
func (d Diff) Drift(prev, cur *graph.Snapshot) float64 {
	prevPkgs := nameSet(prev.FirstPartyPackages())
	curPkgs := nameSet(cur.FirstPartyPackages())
	prevEdges := edgeSet(prev.FirstPartyEdges())
	curEdges := edgeSet(cur.FirstPartyEdges())

	unionN := unionSize(prevPkgs, curPkgs) + unionSize(prevEdges, curEdges)
	if unionN == 0 {
		return 0
	}
	changed := len(d.PackagesAdded) + len(d.PackagesRemoved) +
		len(d.EdgesAdded) + len(d.EdgesRemoved)
	return float64(changed) / float64(unionN)
}

func Compare(prev, cur *graph.Snapshot) Diff {
	prevPkgs := nameSet(prev.FirstPartyPackages())
	curPkgs := nameSet(cur.FirstPartyPackages())

	d := Diff{}
	for name := range curPkgs {
		if !prevPkgs[name] {
			d.PackagesAdded = append(d.PackagesAdded, name)
		}
	}
	for name := range prevPkgs {
		if !curPkgs[name] {
			d.PackagesRemoved = append(d.PackagesRemoved, name)
		}
	}
	sort.Strings(d.PackagesAdded)
	sort.Strings(d.PackagesRemoved)

	prevEdges := edgeSet(prev.FirstPartyEdges())
	curEdges := edgeSet(cur.FirstPartyEdges())
	for e := range curEdges {
		if !prevEdges[e] {
			d.EdgesAdded = append(d.EdgesAdded, [2]string{e.from, e.to})
		}
	}
	for e := range prevEdges {
		if !curEdges[e] {
			d.EdgesRemoved = append(d.EdgesRemoved, [2]string{e.from, e.to})
		}
	}
	sortEdges(d.EdgesAdded)
	sortEdges(d.EdgesRemoved)
	return d
}

func nameSet(pkgs []*graph.Package) map[string]bool {
	m := make(map[string]bool, len(pkgs))
	for _, p := range pkgs {
		m[p.ImportPath] = true
	}
	return m
}

type edge struct{ from, to string }

func edgeSet(edges [][2]string) map[edge]bool {
	m := make(map[edge]bool, len(edges))
	for _, e := range edges {
		m[edge{from: e[0], to: e[1]}] = true
	}
	return m
}

func unionSize[K comparable](a, b map[K]bool) int {
	seen := make(map[K]bool, len(a)+len(b))
	for k := range a {
		seen[k] = true
	}
	for k := range b {
		seen[k] = true
	}
	return len(seen)
}

func sortEdges(es [][2]string) {
	sort.Slice(es, func(i, j int) bool {
		if es[i][0] != es[j][0] {
			return es[i][0] < es[j][0]
		}
		return es[i][1] < es[j][1]
	})
}
