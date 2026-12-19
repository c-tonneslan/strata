# strata

A Go CLI that maps how a codebase's architecture drifts over its git history.

Point it at a Go repo and pick how many commits to sample. strata walks the timeline, extracts the package import graph at each sample point, computes structural diffs between consecutive snapshots (packages born, packages died, new edges, severed edges), and writes one self-contained HTML report you can open in any browser.

```
strata -samples 12 -out report.html ~/Desktop/some-go-repo
```

The output is a single HTML file. The sidebar lists every sampled commit with a drift score. Clicking one renders the import graph at that commit (Cytoscape force-directed) and shows exactly which packages and edges changed since the previous snapshot.

## Why

Code review tools show you what changed in a diff. Tag pages show you what shipped in a release. Neither of those answers the question "how did the *shape* of this codebase evolve?" Which packages survived three years and which were spun up and deleted in a month? Which subsystems quietly accumulated dependencies on each other? When did internal/api/v2 start importing internal/auth (which is exactly when the security review should have happened)?

I wrote strata to answer that. The drift score makes the answer skim-able: identical graph between two commits is drift 0, totally disjoint graph is drift 1. Spikes flag architectural events worth a closer look. v1 → v2 module renames, big refactors, accidental cyclic deps.

## How it works

```
   git log --reverse
        │
        ▼
   Sample N commits across the timeline
        │
        ▼
   For each commit (in a temp worktree):
        │
        ├── git worktree add --detach <sha>
        ├── go list -json -deps ./...    ◄── import graph
        └── git worktree remove
        │
        ▼
   Diff consecutive snapshots
        │
        ▼
   Render single self-contained HTML
```

The graph extractor shells out to `go list` instead of using go/packages directly. That dodges every Go-version, toolchain, and module-cache issue you'd hit when checking out a 3-year-old commit: whatever Go is on `PATH` does the right thing.

Worktrees are torn down after each snapshot, so a 20-sample run never has more than one historical checkout on disk at a time.

## Output

The HTML report is one file. No build step. Cytoscape.js is loaded from a CDN. Everything else (data, styling, JS) is inlined.

What you see:

- **Sidebar:** every sampled commit, with a drift percentage. Green is low drift, amber medium, red high.
- **Graph:** Cytoscape force-directed layout of the import graph at the selected commit. Hover a node to highlight it.
- **Structural changes panel:** four lists side by side — packages added, packages removed, edges added, edges removed (compared to the previous sampled commit).

The drift score is the symmetric difference of nodes plus edges over their union — bounded 0 to 1, intuitive to skim.

## Running

```
go install github.com/c-tonneslan/strata/cmd/strata@latest

strata -samples 12 -out report.html /path/to/go/repo
open report.html
```

Flags:

```
-samples   number of commits to sample, evenly spaced (default 10)
-out       output HTML report path (default strata.html)
-v         verbose progress logging
```

The repo argument must be a local path. strata uses git worktrees, so the path needs to be a regular clone (not a bare repo). First and last commits are always included regardless of `-samples`.

## Tests

```
go test ./...
```

The git package has table-driven sampler tests. The graph package has parse-and-filter tests that don't require a real repo. The diff package has tests for the four diff buckets plus drift bounds. The report package has a snapshot test that verifies the embedded JSON includes the expected packages and edges.

## What's not in v1

- Edge type classification (does foo import bar for a type, a function, or just a package init?). Possible with `go list -json -test` plus AST inspection.
- Per-package size deltas. Trivial to add, just kept it out of v1 because the visualization gets noisy.
- Non-Go repos. The architecture is generic; only the extractor is Go-specific. A treesitter-based extractor for Python or TypeScript would slot in behind the same interface.
- Streaming output. The report is rendered once at the end; for a long sweep across hundreds of commits, incremental writes would be nice.

## License

MIT
