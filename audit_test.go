package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func ev(src, subj, outcome string, claims, commits []string, rationale string) Event {
	return Event{Index: 1, Source: src, Subject: subj, Outcome: outcome, Claims: claims, Commits: commits, Rationale: rationale}
}

func TestBaguaTagAndByte(t *testing.T) {
	b := NewBagua("li", true)
	if b.Tag() != "[bagua:li:101:5:evidenced-policy:ground]" {
		t.Fatal(b.Tag())
	}
	if b.Byte != 5+64+128 {
		t.Fatalf("byte %d", b.Byte)
	}
	if OracleByte(7, 2, true, false) != 7+16+64 {
		t.Fatal("oracle")
	}
	if NewBagua("nope", false).Trigram != "kan" {
		t.Fatal("unknown should be kan")
	}
}

func TestFold(t *testing.T) {
	cases := []struct {
		in   []string
		want string
	}{
		{nil, "kun"},
		{[]string{"li", "qian"}, "li"},
		{[]string{"li", "kan", "xun"}, "xun"},
		{[]string{"li", "kan"}, "kan"},
		{[]string{"xun", "gen"}, "gen"},
		{[]string{"li", "weird"}, "kan"},
		{[]string{"dui", "zhen"}, "dui"},
	}
	for _, c := range cases {
		if got := Fold(c.in); got != c.want {
			t.Errorf("Fold(%v)=%s want %s", c.in, got, c.want)
		}
	}
}

func TestTrigramTableConsistent(t *testing.T) {
	if len(trigrams) != 8 || len(precedence) != 8 {
		t.Fatal("table size")
	}
	for _, tr := range trigrams {
		want := 0
		for i, c := range tr.Bits {
			if c == '1' {
				want += 1 << (2 - i)
			}
		}
		if want != tr.Code {
			t.Errorf("%s bits %s code %d", tr.Name, tr.Bits, tr.Code)
		}
	}
	if _, ok := LookupTrigram("☲"); !ok {
		t.Fatal("glyph lookup")
	}
}

func TestParseEventsArrayAndNDJSON(t *testing.T) {
	arr, is := ParseEvents([]byte(`[{"source":"a","subject":"b","claims":"x/y.go"},{"source":"c"}]`))
	if len(is) != 0 || len(arr) != 2 || arr[0].Claims[0] != "x/y.go" {
		t.Fatalf("%v %v", arr, is)
	}
	nd, is := ParseEvents([]byte("{\"source\":\"a\",\"subject\":\"b\"}\n\nnot json\n[1]\n"))
	if len(nd) != 1 || len(is) != 2 {
		t.Fatalf("%v %v", nd, is)
	}
	_, is = ParseEvents([]byte(`[1,"x"]`))
	if len(is) != 2 {
		t.Fatal(is)
	}
	_, is = ParseEvents([]byte(`[{"source":5,"claims":{"a":1}}]`))
	if len(is) != 1 || !strings.Contains(is[0].Msg, "claims") {
		t.Fatal(is)
	}
	if e, i := ParseEvents(nil); e != nil || i != nil {
		t.Fatal("empty")
	}
}

func TestRule1MissingEvidence(t *testing.T) {
	clean := ev("a", "b", "done", nil, []string{"8d27345"}, "gate: go test PASS")
	noGate := ev("a", "b", "done", nil, []string{"8d27345"}, "did stuff")
	noCommit := ev("a", "b", "done", nil, []string{"fixed it"}, "gate: ok PASS")
	checks := ev("a", "b", "done", nil, []string{"abcdef1234"}, "checks: vet")
	wip := ev("a", "b", "in_progress", nil, nil, "")
	if f := CheckEvidence([]Event{clean, checks, wip}); len(f) != 0 {
		t.Fatalf("unexpected %v", f)
	}
	f := CheckEvidence([]Event{noGate, noCommit})
	if len(f) != 2 || f[0].Rule != RuleMissingEvidence || f[0].Downgrade != "li->kan" || f[0].Bagua.Trigram != "kan" {
		t.Fatalf("%+v", f)
	}
	if f[0].Detail[0] != "gate" || f[1].Detail[0] != "commit hash" {
		t.Fatalf("%+v", f)
	}
	if HasGate(Event{Gate: "gate: x FAIL"}) {
		t.Fatal("FAIL is not a gate pass")
	}
	if !HasGate(Event{Checks: "vet ok"}) || !HasGate(Event{Gate: "PASS"}) {
		t.Fatal("checks/gate field")
	}
}

func TestRule2StaleClaim(t *testing.T) {
	exists := func(p string) bool { return p == "cmd/main.go" }
	events := []Event{
		ev("a", "b", "done", []string{"cmd/main.go", "free text claim"}, nil, ""),
		ev("a", "c", "done", []string{"gone/x.go", "../escape.go", "/etc/passwd"}, nil, ""),
		ev("a", "d", "in_progress", []string{"gone/y.go"}, nil, ""),
	}
	f := CheckStale(events, exists)
	if len(f) != 1 {
		t.Fatalf("%+v", f)
	}
	if f[0].Bagua.Trigram != "kan" || f[0].Forces != "dui" || len(f[0].Detail) != 3 {
		t.Fatalf("%+v", f[0])
	}
}

func TestClaimPathAndOverlap(t *testing.T) {
	if p, ok := ClaimPath("path: ./a//b/"); !ok || p != "a/b" {
		t.Fatal(p, ok)
	}
	for _, s := range []string{"", "hello", "two words.go", "https://x.y/z"} {
		if _, ok := ClaimPath(s); ok {
			t.Errorf("%q should not be a path", s)
		}
	}
	if !PathsOverlap("pkg", "pkg/x/y.go") || !PathsOverlap("a/b", "a/b") || !PathsOverlap(".", "a") {
		t.Fatal("expected overlap")
	}
	if PathsOverlap("pkg", "pkgs/x.go") || PathsOverlap("a/b.go", "a/c.go") {
		t.Fatal("unexpected overlap")
	}
}

func TestRule3Tension(t *testing.T) {
	a := Event{Index: 1, Source: "a", Subject: "s", Outcome: "in_progress", Claims: []string{"pkg/"}}
	b := Event{Index: 2, Source: "b", Subject: "s", Outcome: "in_progress", Claims: []string{"pkg/x/y.go"}}
	f := CheckTension([]Event{a, b})
	if len(f) != 1 || f[0].Bagua.Trigram != "xun" || !strings.Contains(f[0].Message, "pkg <-> pkg/x/y.go") {
		t.Fatalf("%+v", f)
	}
	// a finishes: no longer live
	done := Event{Index: 3, Source: "a", Subject: "s", Outcome: "done"}
	if f := CheckTension([]Event{a, b, done}); len(f) != 0 {
		t.Fatalf("%+v", f)
	}
	// same agent re-claiming is not a conflict
	b2 := Event{Index: 4, Source: "a", Subject: "s", Outcome: "in_progress", Claims: []string{"pkg/z.go"}}
	if f := CheckTension([]Event{a, b2}); len(f) != 0 {
		t.Fatalf("%+v", f)
	}
	// disjoint
	c := Event{Index: 5, Source: "c", Subject: "s", Outcome: "in_progress", Claims: []string{"other/x.go"}}
	if f := CheckTension([]Event{a, c}); len(f) != 0 {
		t.Fatalf("%+v", f)
	}
}

func TestRule4Schema(t *testing.T) {
	f := CheckSchema([]Event{{Index: 1, Source: "a", Subject: "b"}, {Index: 2, Subject: "b"}, {Index: 3, Source: " "}})
	if len(f) != 2 || f[0].Rule != RuleSchemaError || f[1].Detail[0] != "source" || len(f[1].Detail) != 2 {
		t.Fatalf("%+v", f)
	}
}

func TestRule5Notes(t *testing.T) {
	notes := []Note{{ID: "1", Refs: []string{"x"}}, {ID: "2"}, {ID: "3", Status: "rejected"}, {ID: "4", Status: "REJECTED", Refs: []string{"y"}}}
	f, st := CheckNotes(notes)
	if st.Total != 4 || st.Rejected != 2 || st.Counted != 2 || st.Grounded != 1 {
		t.Fatalf("%+v", st)
	}
	if len(f) != 1 || !f[0].Advisory || f[0].Bagua.Trigram != "kun" || f[0].Rule != RuleUngrounded {
		t.Fatalf("%+v", f)
	}
}

func TestParseNotesShapes(t *testing.T) {
	cases := map[string]int{
		`[{"id":"a"},{"id":"b"}]`:                 2,
		`{"id":"a","title":"t"}`:                  1,
		`{"notes":[{"id":"a"}]}`:                  1,
		`{"n1":{"title":"x"},"n2":{"title":"y"}}`: 2,
	}
	for in, want := range cases {
		n, is := ParseNotes([]byte(in))
		if len(n) != want || len(is) != 0 {
			t.Errorf("%s: %v %v", in, n, is)
		}
	}
	n, _ := ParseNotes([]byte(`{"n1":{"title":"x"}}`))
	if n[0].ID != "n1" {
		t.Fatal(n[0].ID)
	}
	n, _ = ParseNotes([]byte(`[{"id":7,"refs":"a.go"}]`))
	if n[0].ID != "7" || len(n[0].Refs) != 1 {
		t.Fatalf("%+v", n)
	}
	if _, is := ParseNotes([]byte(`[3]`)); len(is) != 1 {
		t.Fatal("non-object note")
	}
	if _, is := ParseNotes([]byte(`"x"`)); len(is) != 1 {
		t.Fatal("scalar")
	}
	if _, is := ParseNotes([]byte(`{bad`)); len(is) != 1 {
		t.Fatal("invalid")
	}
}

func TestParseInventory(t *testing.T) {
	data, err := os.ReadFile("testdata/inventory.toml")
	if err != nil {
		t.Fatal(err)
	}
	h := ParseInventory(string(data))
	if len(h) != 2 {
		t.Fatalf("%+v", h)
	}
	if h[0] != (Host{"alpha", "active", "x86_64-linux", "builder # not a comment"}) {
		t.Fatalf("%+v", h[0])
	}
	if h[1].Name != "beta.local" || h[1].Status != "retired" {
		t.Fatalf("%+v", h[1])
	}
	if len(ParseInventory("garbage\n[[hosts.x]]\n[hosts.y\n")) != 0 {
		t.Fatal("tolerant parser should ignore malformed headers")
	}
}

func TestOverallPrecedence(t *testing.T) {
	mk := func(tr string, adv bool) Finding {
		f := newFinding("x", tr, "s", "m")
		f.Advisory = adv
		return f
	}
	if o := Overall(nil, true); o.Trigram != "li" || !o.Holds {
		t.Fatalf("%+v", o)
	}
	if o := Overall(nil, false); o.Trigram != "kan" {
		t.Fatalf("%+v", o)
	}
	if o := Overall([]Finding{mk("kun", true)}, true); o.Trigram != "li" {
		t.Fatal("advisory must not change posture")
	}
	if o := Overall([]Finding{mk("kan", false)}, true); o.Trigram != "kan" {
		t.Fatal("kan")
	}
	if o := Overall([]Finding{mk("kan", false), mk("xun", false)}, true); o.Trigram != "xun" {
		t.Fatal("xun")
	}
}

func TestExitCode(t *testing.T) {
	if ExitCode([]Finding{newFinding(RuleStaleClaim, "kan", "", "")}) != 0 {
		t.Fatal("stale alone is exit 0")
	}
	if ExitCode([]Finding{newFinding(RuleTension, "xun", "", "")}) != 1 || ExitCode([]Finding{newFinding(RuleSchemaError, "kan", "", "")}) != 1 {
		t.Fatal("exit 1")
	}
}

func TestRunCleanFixture(t *testing.T) {
	r := Run(InputOptions{Events: "testdata/clean.ndjson", Notes: "testdata/notes.json", Repo: "testdata/repo"})
	// repo has no .git of its own but lives in this git checkout, so HEAD resolves.
	for _, f := range r.Findings {
		if f.Rule != RuleUngrounded {
			t.Errorf("unexpected finding %+v", f)
		}
	}
	if r.Exit != 0 || r.Bagua.Trigram != "li" || r.Summary.Notes.Rejected != 1 {
		t.Fatalf("%+v", r)
	}
}

func TestRunProblemsFixture(t *testing.T) {
	r := Run(InputOptions{Events: "testdata/problems.json", Repo: "testdata/repo", Inventory: "testdata/inventory.toml"})
	rules := map[string]int{}
	for _, f := range r.Findings {
		rules[f.Rule]++
	}
	if rules[RuleMissingEvidence] != 2 || rules[RuleStaleClaim] != 1 || rules[RuleTension] != 1 || rules[RuleSchemaError] != 1 {
		t.Fatalf("%v", rules)
	}
	if r.Bagua.Trigram != "xun" || r.Exit != 1 || r.Summary.Hosts != 2 {
		t.Fatalf("%s exit=%d", r.Tag, r.Exit)
	}
}

func TestRunMissingInputs(t *testing.T) {
	r := Run(InputOptions{})
	if r.Bagua.Trigram != "kan" || r.Exit != 0 || len(r.Findings) != 0 {
		t.Fatalf("%+v", r)
	}
	r = Run(InputOptions{Events: "nope.json", Notes: "nope2", Inventory: "nope3", Repo: "nope4"})
	if len(r.Findings) != 4 || r.Bagua.Trigram != "kan" || r.Exit != 0 {
		t.Fatalf("%+v", r.Findings)
	}
	empty := filepath.Join(t.TempDir(), "inv.toml")
	os.WriteFile(empty, []byte("x=1"), 0o600)
	if r := Run(InputOptions{Inventory: empty}); len(r.Findings) != 1 || r.Findings[0].Rule != RuleMissingInput {
		t.Fatalf("%+v", r.Findings)
	}
}
