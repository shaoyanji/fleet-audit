package main

import (
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Rule identifiers used in findings.
const (
	RuleMissingEvidence = "missing_evidence"
	RuleStaleClaim      = "stale_claim"
	RuleTension         = "tension"
	RuleSchemaError     = "schema_error"
	RuleUngrounded      = "ungrounded"
	RuleMissingInput    = "missing_input"
	RuleMalformedNote   = "malformed_note"
)

// Finding is one audit result.
type Finding struct {
	Rule      string   `json:"rule"`
	Subject   string   `json:"subject"`
	Message   string   `json:"message"`
	Detail    []string `json:"detail,omitempty"`
	Downgrade string   `json:"downgrade,omitempty"`
	Forces    string   `json:"forces,omitempty"`
	Advisory  bool     `json:"advisory,omitempty"`
	Tag       string   `json:"tag"`
	Bagua     Bagua    `json:"bagua"`
}

func newFinding(rule, trigram, subject, msg string) Finding {
	b := NewBagua(trigram, false)
	return Finding{Rule: rule, Subject: subject, Message: msg, Tag: b.Tag(), Bagua: b}
}

var (
	commitRe = regexp.MustCompile(`^[0-9a-fA-F]{7,64}$`)
	gateRe   = regexp.MustCompile(`(?is)\bgate:.*\bPASS\b`)
	checksRe = regexp.MustCompile(`(?i)\bchecks:`)
)

// HasCommit reports whether any entry looks like a commit hash.
func HasCommit(commits []string) bool {
	for _, c := range commits {
		if commitRe.MatchString(strings.TrimSpace(c)) {
			return true
		}
	}
	return false
}

// HasGate reports whether the event names a gate: "gate: ... PASS" in the
// gate, rationale or claims text, or "checks:..." text, or a non-empty
// checks field.
func HasGate(e Event) bool {
	if strings.TrimSpace(e.Checks) != "" {
		return true
	}
	texts := append([]string{e.Gate, e.Rationale}, e.Claims...)
	for _, t := range texts {
		if gateRe.MatchString(t) || checksRe.MatchString(t) {
			return true
		}
	}
	// A gate field containing "PASS" without the "gate:" prefix also counts.
	return regexp.MustCompile(`(?i)\bPASS\b`).MatchString(e.Gate)
}

// ClaimPath extracts a repo-relative path from a claim string. Free-text
// claims (spaces, URLs, no path shape) return ok=false.
func ClaimPath(claim string) (string, bool) {
	c := strings.TrimSpace(claim)
	for _, p := range []string{"path:", "file:"} {
		c = strings.TrimSpace(strings.TrimPrefix(c, p))
	}
	if c == "" || strings.ContainsAny(c, " \t") || strings.Contains(c, "://") {
		return "", false
	}
	if !strings.Contains(c, "/") && !strings.Contains(filepath.Base(c), ".") {
		return "", false
	}
	return path.Clean(c), true
}

// PathsOverlap reports whether a and b are equal or one is a path-component
// prefix of the other.
func PathsOverlap(a, b string) bool {
	a, b = strings.Trim(path.Clean(a), "/"), strings.Trim(path.Clean(b), "/")
	if a == "." || b == "." || a == "" || b == "" {
		return true // repo root overlaps everything
	}
	return a == b || strings.HasPrefix(a, b+"/") || strings.HasPrefix(b, a+"/")
}

// RepoInfo describes the optional --repo input.
type RepoInfo struct {
	Dir    string `json:"dir"`
	Head   string `json:"head,omitempty"`
	Usable bool   `json:"usable"` // directory exists and claim paths can be checked
}

// GitHead resolves HEAD via `git -C dir rev-parse HEAD`.
func GitHead(dir string) (string, error) {
	out, err := exec.Command("git", "-C", dir, "rev-parse", "HEAD").Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// CheckEvidence implements rule 1.
func CheckEvidence(events []Event) []Finding {
	var out []Finding
	for _, e := range events {
		if e.Outcome != "done" {
			continue
		}
		var missing []string
		if !HasCommit(e.Commits) {
			missing = append(missing, "commit hash")
		}
		if !HasGate(e) {
			missing = append(missing, "gate")
		}
		if len(missing) == 0 {
			continue
		}
		f := newFinding(RuleMissingEvidence, "kan", e.Label(), "outcome=done without "+strings.Join(missing, " and "))
		f.Downgrade = "li->kan"
		f.Detail = missing
		out = append(out, f)
	}
	return out
}

// CheckStale implements rule 2. exists reports whether a repo-relative path exists.
func CheckStale(events []Event, exists func(string) bool) []Finding {
	var out []Finding
	for _, e := range events {
		if e.Outcome != "done" {
			continue
		}
		var gone []string
		for _, c := range e.Claims {
			if p, ok := ClaimPath(c); ok && (!filepath.IsLocal(filepath.FromSlash(p)) || !exists(p)) {
				gone = append(gone, p)
			}
		}
		if len(gone) == 0 {
			continue
		}
		f := newFinding(RuleStaleClaim, "kan", e.Label(), "claimed path(s) not present in repo: "+strings.Join(gone, ", "))
		f.Forces = "dui"
		f.Detail = gone
		out = append(out, f)
	}
	return out
}

// CheckTension implements rule 3. The live claim of an agent (source+subject)
// is its latest event; it is live when that event is in_progress.
func CheckTension(events []Event) []Finding {
	latest := map[string]Event{}
	var keys []string
	for _, e := range events {
		k := e.Source + "\x00" + e.Subject
		if _, ok := latest[k]; !ok {
			keys = append(keys, k)
		}
		latest[k] = e
	}
	var live []Event
	for _, k := range keys {
		if e := latest[k]; e.Outcome == "in_progress" {
			live = append(live, e)
		}
	}
	var out []Finding
	for i := 0; i < len(live); i++ {
		for j := i + 1; j < len(live); j++ {
			a, b := live[i], live[j]
			var conflicts []string
			for _, ca := range a.Claims {
				pa, ok := ClaimPath(ca)
				if !ok {
					continue
				}
				for _, cb := range b.Claims {
					if pb, ok := ClaimPath(cb); ok && PathsOverlap(pa, pb) {
						conflicts = append(conflicts, fmt.Sprintf("%s <-> %s", pa, pb))
					}
				}
			}
			if len(conflicts) == 0 {
				continue
			}
			sort.Strings(conflicts)
			f := newFinding(RuleTension, "xun", a.Label()+" vs "+b.Label(),
				"overlapping live claims: "+strings.Join(conflicts, "; "))
			f.Detail = conflicts
			out = append(out, f)
		}
	}
	return out
}

// CheckSchema implements rule 4.
func CheckSchema(events []Event) []Finding {
	var out []Finding
	for _, e := range events {
		var missing []string
		if strings.TrimSpace(e.Source) == "" {
			missing = append(missing, "source")
		}
		if strings.TrimSpace(e.Subject) == "" {
			missing = append(missing, "subject")
		}
		if len(missing) > 0 {
			f := newFinding(RuleSchemaError, "kan", fmt.Sprintf("event#%d", e.Index), "missing "+strings.Join(missing, " and "))
			f.Detail = missing
			out = append(out, f)
		}
	}
	return out
}

// NoteStats are the counts after excluding rejected notes.
type NoteStats struct {
	Total    int `json:"total"`
	Rejected int `json:"rejected"`
	Counted  int `json:"counted"`
	Grounded int `json:"grounded"`
}

// CheckNotes implements rule 5.
func CheckNotes(notes []Note) ([]Finding, NoteStats) {
	var out []Finding
	st := NoteStats{Total: len(notes)}
	for _, n := range notes {
		if n.Rejected() {
			st.Rejected++
			continue
		}
		st.Counted++
		if len(n.Refs) == 0 {
			f := newFinding(RuleUngrounded, "kun", "note "+n.ID, "note has no refs")
			f.Advisory = true
			out = append(out, f)
			continue
		}
		st.Grounded++
	}
	return out, st
}

// Overall implements rule 6 using fan-in precedence over non-advisory
// findings. With nothing inspected the result is kan.
func Overall(findings []Finding, inspected bool) Bagua {
	var names []string
	for _, f := range findings {
		if !f.Advisory {
			names = append(names, f.Bagua.Trigram)
		}
	}
	if len(names) == 0 {
		if !inspected {
			return NewBagua("kan", false)
		}
		return NewBagua("li", true)
	}
	return NewBagua(Fold(names), false)
}

// ExitCode is 1 when any tension or schema_error finding exists.
func ExitCode(findings []Finding) int {
	for _, f := range findings {
		if f.Rule == RuleTension || f.Rule == RuleSchemaError {
			return 1
		}
	}
	return 0
}

// InputOptions are the CLI inputs.
type InputOptions struct {
	Events, Notes, Inventory, Repo string
}

// InputStatus records how each input was handled.
type InputStatus struct {
	Name   string `json:"name"`
	Path   string `json:"path,omitempty"`
	Status string `json:"status"` // ok | absent | unreadable
	Tag    string `json:"tag"`
}

// Summary holds headline counts.
type Summary struct {
	Events      int       `json:"events"`
	EventsDone  int       `json:"events_done"`
	EventsLive  int       `json:"events_in_progress"`
	Notes       NoteStats `json:"notes"`
	Hosts       int       `json:"hosts"`
	Findings    int       `json:"findings"`
	Advisories  int       `json:"advisories"`
	Tensions    int       `json:"tensions"`
	SchemaError int       `json:"schema_errors"`
}

// Report is the full audit result.
type Report struct {
	Bagua    Bagua         `json:"bagua"`
	Tag      string        `json:"tag"`
	Exit     int           `json:"exit"`
	Inputs   []InputStatus `json:"inputs"`
	Repo     *RepoInfo     `json:"repo,omitempty"`
	Hosts    []Host        `json:"hosts,omitempty"`
	Summary  Summary       `json:"summary"`
	Findings []Finding     `json:"findings"`
}

// Run executes the audit for the given inputs.
func Run(o InputOptions) Report {
	r := Report{Findings: []Finding{}}
	inspected := false
	addInput := func(name, p, status string) {
		tr := "li"
		if status != "ok" {
			tr = "kan"
		}
		r.Inputs = append(r.Inputs, InputStatus{name, p, status, NewBagua(tr, status == "ok").Tag()})
	}
	missing := func(name, p, why string) {
		addInput(name, p, "unreadable")
		r.Findings = append(r.Findings, newFinding(RuleMissingInput, "kan", name, why))
	}
	issueFindings := func(name string, is []ParseIssue, rule string) {
		for _, is := range is {
			r.Findings = append(r.Findings, newFinding(rule, "kan", fmt.Sprintf("%s #%d", name, is.Index), is.Msg))
		}
	}

	var events []Event
	if o.Events == "" {
		addInput("events", "", "absent")
	} else if data, err := os.ReadFile(o.Events); err != nil {
		missing("events", o.Events, "cannot read events file: "+err.Error())
	} else {
		var issues []ParseIssue
		events, issues = ParseEvents(data)
		addInput("events", o.Events, "ok")
		inspected = inspected || len(events) > 0
		issueFindings("events", issues, RuleSchemaError)
		r.Findings = append(r.Findings, CheckSchema(events)...)
	}

	var notes []Note
	if o.Notes == "" {
		addInput("notes", "", "absent")
	} else if data, err := os.ReadFile(o.Notes); err != nil {
		missing("notes", o.Notes, "cannot read notes file: "+err.Error())
	} else {
		var issues []ParseIssue
		notes, issues = ParseNotes(data)
		addInput("notes", o.Notes, "ok")
		inspected = inspected || len(notes) > 0
		issueFindings("notes", issues, RuleMalformedNote)
	}

	if o.Inventory == "" {
		addInput("inventory", "", "absent")
	} else if data, err := os.ReadFile(o.Inventory); err != nil {
		missing("inventory", o.Inventory, "cannot read inventory file: "+err.Error())
	} else {
		r.Hosts = ParseInventory(string(data))
		if len(r.Hosts) == 0 {
			missing("inventory", o.Inventory, "no [hosts.NAME] entries found")
		} else {
			addInput("inventory", o.Inventory, "ok")
			inspected = true
		}
	}

	exists := func(string) bool { return true }
	if o.Repo == "" {
		addInput("repo", "", "absent")
	} else if st, err := os.Stat(o.Repo); err != nil || !st.IsDir() {
		missing("repo", o.Repo, "repo directory not accessible")
	} else {
		ri := &RepoInfo{Dir: o.Repo, Usable: true}
		r.Repo = ri
		if head, err := GitHead(o.Repo); err != nil {
			missing("repo", o.Repo, "cannot resolve HEAD via git rev-parse: "+err.Error())
		} else {
			ri.Head = head
			addInput("repo", o.Repo, "ok")
			inspected = true
		}
		root := o.Repo
		exists = func(p string) bool { _, err := os.Stat(filepath.Join(root, filepath.FromSlash(p))); return err == nil }
	}

	r.Findings = append(r.Findings, CheckEvidence(events)...)
	if r.Repo != nil {
		r.Findings = append(r.Findings, CheckStale(events, exists)...)
	}
	r.Findings = append(r.Findings, CheckTension(events)...)
	nf, ns := CheckNotes(notes)
	r.Findings = append(r.Findings, nf...)

	r.Summary = Summary{Events: len(events), Notes: ns, Hosts: len(r.Hosts), Findings: len(r.Findings)}
	for _, e := range events {
		switch e.Outcome {
		case "done":
			r.Summary.EventsDone++
		case "in_progress":
			r.Summary.EventsLive++
		}
	}
	for _, f := range r.Findings {
		if f.Advisory {
			r.Summary.Advisories++
		}
		switch f.Rule {
		case RuleTension:
			r.Summary.Tensions++
		case RuleSchemaError:
			r.Summary.SchemaError++
		}
	}
	r.Bagua = Overall(r.Findings, inspected)
	r.Tag = r.Bagua.Tag()
	r.Exit = ExitCode(r.Findings)
	return r
}
