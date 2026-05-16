package git

import "testing"

func TestSample(t *testing.T) {
	commits := make([]Commit, 100)
	for i := range commits {
		commits[i].SHA = string(rune('a' + i%26))
	}

	cases := []struct {
		name string
		n    int
		want int
	}{
		{"n0", 0, 0},
		{"n1", 1, 1},
		{"n5", 5, 5},
		{"n100", 100, 100},
		{"n200", 200, 100},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Sample(commits, tc.n)
			if len(got) != tc.want {
				t.Errorf("Sample(_, %d) = %d items, want %d", tc.n, len(got), tc.want)
			}
		})
	}
}

func TestSampleFirstAndLast(t *testing.T) {
	commits := []Commit{{SHA: "a"}, {SHA: "b"}, {SHA: "c"}, {SHA: "d"}, {SHA: "e"}}
	got := Sample(commits, 3)
	if len(got) != 3 {
		t.Fatalf("expected 3, got %d", len(got))
	}
	if got[0].SHA != "a" {
		t.Errorf("expected first SHA a, got %s", got[0].SHA)
	}
	if got[len(got)-1].SHA != "e" {
		t.Errorf("expected last SHA e, got %s", got[len(got)-1].SHA)
	}
}
