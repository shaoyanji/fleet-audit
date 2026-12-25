package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVersion(t *testing.T) {
	if version == "" {
		t.Fatal("empty version")
	}
}

func TestCLIRunJSONAndExit(t *testing.T) {
	var out, errb bytes.Buffer
	code := cli([]string{"run", "--json", "--events", "testdata/problems.json", "--repo", "testdata/repo"}, &out, &errb)
	if code != 1 {
		t.Fatalf("exit %d stderr %s", code, errb.String())
	}
	var r struct {
		Bagua    map[string]any   `json:"bagua"`
		Findings []map[string]any `json:"findings"`
	}
	if err := json.Unmarshal(out.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if r.Bagua["trigram"] != "xun" || len(r.Findings) == 0 {
		t.Fatalf("%v", r.Bagua)
	}
	for _, f := range r.Findings {
		if _, ok := f["bagua"].(map[string]any); !ok || f["tag"] == "" {
			t.Fatalf("finding without tag: %v", f)
		}
	}
}

func TestCLIRunCleanTextAndHTML(t *testing.T) {
	var out, errb bytes.Buffer
	html := filepath.Join(t.TempDir(), "r.html")
	code := cli([]string{"run", "--events", "testdata/clean.ndjson", "--html", html}, &out, &errb)
	if code != 0 || !strings.Contains(out.String(), "[bagua:li:101:5:evidenced-policy:ground]") {
		t.Fatalf("code %d\n%s", code, out.String())
	}
	b, err := os.ReadFile(html)
	if err != nil || !strings.Contains(string(b), "[bagua:li:101:5:evidenced-policy:ground]") {
		t.Fatal(err, string(b))
	}
}

func TestHTMLEscapes(t *testing.T) {
	r := Report{Findings: []Finding{newFinding("x", "kan", "<script>alert(1)</script>", "m")}}
	var b bytes.Buffer
	if err := WriteHTML(&b, r); err != nil || strings.Contains(b.String(), "<script>") {
		t.Fatal("not escaped", err)
	}
}

func TestCLIExplain(t *testing.T) {
	var out, errb bytes.Buffer
	if code := cli([]string{"explain"}, &out, &errb); code != 0 || !strings.Contains(out.String(), "gen > xun > kan > dui > zhen > li > qian > kun") {
		t.Fatalf("%d %s", code, out.String())
	}
	out.Reset()
	if code := cli([]string{"explain", "KAN"}, &out, &errb); code != 0 || !strings.Contains(out.String(), "[bagua:kan:010:2:ontology-only:uncertainty]") || !strings.Contains(out.String(), "blocks qian and zhen") {
		t.Fatalf("%d %s", code, out.String())
	}
	if code := cli([]string{"explain", "bogus"}, &out, &errb); code != 2 {
		t.Fatal(code)
	}
}

func TestCLIUsageErrors(t *testing.T) {
	var out, errb bytes.Buffer
	for _, a := range [][]string{{}, {"nope"}, {"run", "--bogus"}, {"run", "extra"}} {
		if code := cli(a, &out, &errb); code != 2 {
			t.Errorf("%v -> %d", a, code)
		}
	}
	if code := cli([]string{"version"}, &out, &errb); code != 0 {
		t.Fatal(code)
	}
}
