package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// Event is one xs turn event.
type Event struct {
	Index     int // 1-based position in the input
	Source    string
	Subject   string
	Action    string
	Outcome   string
	Rationale string
	At        string
	Gate      string
	Checks    string
	Claims    []string
	Commits   []string
}

// Label is a short human reference for messages.
func (e Event) Label() string {
	return fmt.Sprintf("event#%d (%s/%s)", e.Index, e.Source, e.Subject)
}

// ParseIssue is a structural problem found while parsing an input.
type ParseIssue struct {
	Index int
	Msg   string
}

// ParseEvents accepts a JSON array or NDJSON. Malformed entries are returned
// as issues; parsing continues with the rest.
func ParseEvents(data []byte) ([]Event, []ParseIssue) {
	trim := bytes.TrimSpace(data)
	if len(trim) == 0 {
		return nil, nil
	}
	var raws []json.RawMessage
	var issues []ParseIssue
	if trim[0] == '[' {
		if err := json.Unmarshal(trim, &raws); err != nil {
			return nil, []ParseIssue{{0, "invalid JSON array: " + err.Error()}}
		}
	} else {
		for i, line := range strings.Split(string(trim), "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			if !json.Valid([]byte(line)) {
				issues = append(issues, ParseIssue{i + 1, "invalid JSON on line " + strconv.Itoa(i+1)})
				raws = append(raws, nil)
				continue
			}
			raws = append(raws, json.RawMessage(line))
		}
	}
	var events []Event
	for i, raw := range raws {
		idx := i + 1
		if raw == nil {
			continue // issue already recorded
		}
		var m map[string]json.RawMessage
		if err := json.Unmarshal(raw, &m); err != nil || m == nil {
			issues = append(issues, ParseIssue{idx, fmt.Sprintf("event#%d is not a JSON object", idx)})
			continue
		}
		ev := Event{Index: idx}
		var bad []string
		str := func(key string) string {
			v, ok := flexString(m[key])
			if !ok {
				bad = append(bad, key)
			}
			return v
		}
		list := func(key string) []string {
			v, ok := flexList(m[key])
			if !ok {
				bad = append(bad, key)
			}
			return v
		}
		ev.Source, ev.Subject, ev.Action = str("source"), str("subject"), str("action")
		ev.Outcome, ev.Rationale, ev.At = str("outcome"), str("rationale"), str("at")
		ev.Gate, ev.Checks = rawText(m["gate"]), rawText(m["checks"])
		ev.Claims, ev.Commits = list("claims"), list("commits")
		ev.Outcome = strings.ToLower(strings.TrimSpace(ev.Outcome))
		if len(bad) > 0 {
			issues = append(issues, ParseIssue{idx, fmt.Sprintf("event#%d has wrongly typed field(s): %s", idx, strings.Join(bad, ", "))})
		}
		events = append(events, ev)
	}
	return events, issues
}

// flexString reads a JSON string or number; null/absent yield "" and ok.
func flexString(raw json.RawMessage) (string, bool) {
	t := bytes.TrimSpace(raw)
	if len(t) == 0 || string(t) == "null" {
		return "", true
	}
	var s string
	if json.Unmarshal(t, &s) == nil {
		return s, true
	}
	var n json.Number
	if json.Unmarshal(t, &n) == nil {
		return n.String(), true
	}
	return "", false
}

// flexList reads a string or an array of strings.
func flexList(raw json.RawMessage) ([]string, bool) {
	t := bytes.TrimSpace(raw)
	if len(t) == 0 || string(t) == "null" {
		return nil, true
	}
	var s string
	if json.Unmarshal(t, &s) == nil {
		if strings.TrimSpace(s) == "" {
			return nil, true
		}
		return []string{s}, true
	}
	var l []string
	if json.Unmarshal(t, &l) == nil {
		var out []string
		for _, x := range l {
			if strings.TrimSpace(x) != "" {
				out = append(out, strings.TrimSpace(x))
			}
		}
		return out, true
	}
	return nil, false
}

// rawText returns a string value as-is, or other JSON as compact text.
func rawText(raw json.RawMessage) string {
	t := bytes.TrimSpace(raw)
	if len(t) == 0 || string(t) == "null" {
		return ""
	}
	var s string
	if json.Unmarshal(t, &s) == nil {
		return s
	}
	return string(t)
}
