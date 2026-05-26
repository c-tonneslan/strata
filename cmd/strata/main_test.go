package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// End-to-end pipeline check: build a small synthetic Go repo, commit twice
// (the second commit introduces a new package that imports the first),
// run strata against it, and confirm the report mentions both packages.
//
// The test shells out to `git` and `go`. CI environments without either
// should skip via `go test -short`.
func TestStrataEndToEnd(t *testing.T) {
	if testing.Short() {
		t.Skip("skip e2e test in short mode")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not on PATH")
	}
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go not on PATH")
	}

	tmp := t.TempDir()
	repo := filepath.Join(tmp, "demo")
	if err := os.MkdirAll(repo, 0o755); err != nil {
		t.Fatal(err)
	}

	run := func(dir string, name string, args ...string) {
		t.Helper()
		cmd := exec.Command(name, args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=strata-test",
			"GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=strata-test",
			"GIT_COMMITTER_EMAIL=test@example.com",
		)
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		if err := cmd.Run(); err != nil {
			t.Fatalf("%s %v: %v\n%s", name, args, err, stderr.String())
		}
	}

	write := func(rel, body string) {
		t.Helper()
		full := filepath.Join(repo, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	run(repo, "git", "init", "--quiet", "-b", "main")
	write("go.mod", "module example.com/demo\n\ngo 1.21\n")
	write("a/a.go", "package a\n\nfunc Hello() string { return \"hi\" }\n")
	write("main.go", "package main\n\nimport \"example.com/demo/a\"\n\nfunc main() { _ = a.Hello() }\n")
	run(repo, "git", "add", ".")
	run(repo, "git", "commit", "--quiet", "-m", "first commit")

	// Second commit adds a second package and a new edge to it.
	write("b/b.go", "package b\n\nimport \"example.com/demo/a\"\n\nfunc Goodbye() string { return a.Hello() }\n")
	write("main.go",
		"package main\n\nimport (\n\t\"example.com/demo/a\"\n\t\"example.com/demo/b\"\n)\n\n"+
			"func main() { _ = a.Hello(); _ = b.Goodbye() }\n")
	run(repo, "git", "add", ".")
	run(repo, "git", "commit", "--quiet", "-m", "add package b")

	// Build the binary from the package source directory (the test's cwd
	// when `go test ./...` invokes it) and invoke it against the synthetic
	// repo.
	pkgDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(tmp, "strata")
	run(pkgDir, "go", "build", "-o", bin, ".")
	cmd := exec.Command(bin, "-samples", "2", "-out", filepath.Join(tmp, "report.html"), repo)
	cmd.Env = append(os.Environ(), "GOFLAGS=") // make sure no parent flags interfere
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("strata run: %v\n%s", err, stderr.String())
	}

	html, err := os.ReadFile(filepath.Join(tmp, "report.html"))
	if err != nil {
		t.Fatalf("read report: %v", err)
	}
	body := string(html)

	// Both packages should appear in the embedded JSON for the second
	// snapshot; the first snapshot only has package a.
	if !strings.Contains(body, "example.com/demo/a") {
		t.Errorf("report missing package a")
	}
	if !strings.Contains(body, "example.com/demo/b") {
		t.Errorf("report missing package b")
	}
}

func TestRefusesToOverwriteWithoutForce(t *testing.T) {
	if testing.Short() {
		t.Skip("skip e2e test in short mode")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not on PATH")
	}
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go not on PATH")
	}

	tmp := t.TempDir()
	repo := filepath.Join(tmp, "demo")
	if err := os.MkdirAll(repo, 0o755); err != nil {
		t.Fatal(err)
	}

	run := func(dir string, name string, args ...string) {
		t.Helper()
		cmd := exec.Command(name, args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=strata-test",
			"GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=strata-test",
			"GIT_COMMITTER_EMAIL=test@example.com",
		)
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		if err := cmd.Run(); err != nil {
			t.Fatalf("%s %v: %v\n%s", name, args, err, stderr.String())
		}
	}

	run(repo, "git", "init", "--quiet", "-b", "main")
	if err := os.WriteFile(filepath.Join(repo, "go.mod"), []byte("module example.com/demo\n\ngo 1.21\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "main.go"), []byte("package main\n\nfunc main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run(repo, "git", "add", ".")
	run(repo, "git", "commit", "--quiet", "-m", "init")

	pkgDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(tmp, "strata")
	run(pkgDir, "go", "build", "-o", bin, ".")

	report := filepath.Join(tmp, "existing.html")
	if err := os.WriteFile(report, []byte("not blank"), 0o644); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command(bin, "-samples", "1", "-out", report, repo)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err == nil {
		t.Fatal("expected non-zero exit when output exists and -f is not passed")
	}
	if !strings.Contains(stderr.String(), "already exists") {
		t.Errorf("expected 'already exists' in stderr, got: %s", stderr.String())
	}

	// Original content untouched.
	got, err := os.ReadFile(report)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "not blank" {
		t.Errorf("report was clobbered: %q", string(got))
	}

	// With -f it should write through.
	cmd = exec.Command(bin, "-f", "-samples", "1", "-out", report, repo)
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("strata -f: %v\n%s", err, stderr.String())
	}
	got, err = os.ReadFile(report)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) == "not blank" {
		t.Errorf("-f did not overwrite")
	}
}
