package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"strings"
)

// WriteJSON writes the report as indented JSON.
func WriteJSON(w io.Writer, r Report) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(r)
}

// WriteText writes a human-readable report.
func WriteText(w io.Writer, r Report) {
	fmt.Fprintf(w, "fleet-audit %s\n%s\n\n", version, r.Tag)
	for _, in := range r.Inputs {
		p := in.Path
		if p == "" {
			p = "-"
		}
		fmt.Fprintf(w, "input %-9s %-10s %s\n", in.Name, in.Status, p)
	}
	if r.Repo != nil && r.Repo.Head != "" {
		fmt.Fprintf(w, "repo HEAD %s\n", r.Repo.Head)
	}
	s := r.Summary
	fmt.Fprintf(w, "\nevents=%d (done=%d in_progress=%d) notes=%d (rejected=%d counted=%d grounded=%d) hosts=%d\n",
		s.Events, s.EventsDone, s.EventsLive, s.Notes.Total, s.Notes.Rejected, s.Notes.Counted, s.Notes.Grounded, s.Hosts)
	fmt.Fprintf(w, "findings=%d (advisory=%d)\n", s.Findings, s.Advisories)
	for _, f := range r.Findings {
		adv := ""
		if f.Advisory {
			adv = " (advisory)"
		}
		fmt.Fprintf(w, "\n- %s%s: %s\n  %s\n  %s\n", f.Rule, adv, f.Subject, f.Message, f.Tag)
		if f.Downgrade != "" {
			fmt.Fprintf(w, "  downgrade: %s\n", f.Downgrade)
		}
		if f.Forces != "" {
			fmt.Fprintf(w, "  forces: %s\n", f.Forces)
		}
	}
	fmt.Fprintf(w, "\nexit=%d\n", r.Exit)
}

// WriteExplain prints the trigram table and guards, or one trigram.
func WriteExplain(w io.Writer, name string) error {
	rows := trigrams
	if name != "" {
		t, ok := LookupTrigram(name)
		if !ok {
			return fmt.Errorf("unknown bagua name %q", name)
		}
		rows = []Trigram{t}
	}
	for _, t := range rows {
		b := NewBagua(t.Name, true)
		fmt.Fprintf(w, "%s %-4s %s code=%d %-18s %-11s %s\n    guard: %s\n", t.Glyph, t.Name, t.Bits, t.Code, t.Meaning, t.Act, b.Tag(), t.Guard)
	}
	if name == "" {
		fmt.Fprintf(w, "\nfan-in precedence: %s\n", strings.Join(precedence, " > "))
		fmt.Fprintln(w, "oracle byte: code + evidence_rank*8 + (pareto_parity ? 64 : 0) + (holds ? 128 : 0)")
		fmt.Fprintln(w, "a stale ref/HEAD downgrades the current posture to kan and forces dui")
	}
	return nil
}

var htmlTmpl = template.Must(template.New("r").Parse(`<!doctype html>
<html lang="en"><head><meta charset="utf-8"><title>fleet-audit report</title>
<style>body{font:14px/1.5 ui-monospace,monospace;margin:2rem;background:#0d1117;color:#e6edf3}
table{border-collapse:collapse}td,th{border:1px solid #30363d;padding:.3rem .6rem;text-align:left}
code{color:#79c0ff}.adv{color:#8b949e}</style></head><body>
<h1>fleet-audit report</h1>
<p><code>{{.Tag}}</code> exit={{.Exit}}</p>
<h2>Inputs</h2><table><tr><th>input</th><th>status</th><th>path</th></tr>
{{range .Inputs}}<tr><td>{{.Name}}</td><td>{{.Status}}</td><td>{{.Path}}</td></tr>{{end}}</table>
{{with .Repo}}{{if .Head}}<p>repo HEAD <code>{{.Head}}</code></p>{{end}}{{end}}
<h2>Summary</h2><p>events={{.Summary.Events}} done={{.Summary.EventsDone}} in_progress={{.Summary.EventsLive}}
notes={{.Summary.Notes.Total}} rejected={{.Summary.Notes.Rejected}} counted={{.Summary.Notes.Counted}}
hosts={{.Summary.Hosts}} findings={{.Summary.Findings}}</p>
<h2>Findings</h2>
{{if .Findings}}<table><tr><th>rule</th><th>subject</th><th>message</th><th>tag</th></tr>
{{range .Findings}}<tr{{if .Advisory}} class="adv"{{end}}><td>{{.Rule}}{{if .Advisory}} (advisory){{end}}</td><td>{{.Subject}}</td><td>{{.Message}}</td><td><code>{{.Tag}}</code></td></tr>{{end}}</table>
{{else}}<p>none</p>{{end}}
{{if .Hosts}}<h2>Hosts</h2><table><tr><th>name</th><th>status</th><th>arch</th><th>role</th></tr>
{{range .Hosts}}<tr><td>{{.Name}}</td><td>{{.Status}}</td><td>{{.Arch}}</td><td>{{.Role}}</td></tr>{{end}}</table>{{end}}
</body></html>
`))

// WriteHTML writes a self-contained HTML report (auto-escaped).
func WriteHTML(w io.Writer, r Report) error { return htmlTmpl.Execute(w, r) }
