package graph

import (
	"strings"
	"testing"
)

func TestParseListSkipsStdAndEmpty(t *testing.T) {
	input := `{"ImportPath":"example.com/foo","Imports":["fmt","example.com/bar"],"Module":{"Path":"example.com"}}
{"ImportPath":"fmt","Standard":true}
{"ImportPath":"example.com/bar","Imports":[],"Module":{"Path":"example.com"}}
`
	pkgs, err := parseList(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	if len(pkgs) != 2 {
		t.Fatalf("expected 2 first-party-or-3p pkgs (no std), got %d: %v", len(pkgs), pkgs)
	}
	if pkgs["example.com/foo"] == nil {
		t.Errorf("missing foo")
	}
	if pkgs["fmt"] != nil {
		t.Errorf("stdlib fmt should be excluded")
	}
}

func TestFirstPartyFilters(t *testing.T) {
	s := &Snapshot{
		ModulePath: "example.com",
		Packages: map[string]*Package{
			"example.com/foo": {ImportPath: "example.com/foo", Imports: []string{"example.com/bar", "github.com/x/y"}, Module: &struct {
				Path string "json:\"Path\""
			}{Path: "example.com"}},
			"example.com/bar": {ImportPath: "example.com/bar", Module: &struct {
				Path string "json:\"Path\""
			}{Path: "example.com"}},
			"github.com/x/y": {ImportPath: "github.com/x/y", Module: &struct {
				Path string "json:\"Path\""
			}{Path: "github.com/x/y"}},
		},
	}
	fp := s.FirstPartyPackages()
	if len(fp) != 2 {
		t.Errorf("expected 2 first-party, got %d", len(fp))
	}
	edges := s.FirstPartyEdges()
	if len(edges) != 1 {
		t.Fatalf("expected 1 first-party edge, got %d: %v", len(edges), edges)
	}
	if edges[0][0] != "example.com/foo" || edges[0][1] != "example.com/bar" {
		t.Errorf("wrong edge: %v", edges)
	}
}
