package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// Note is one agent note.
type Note struct {
	ID, Kind, Title, Status, Summary, Body string
	Refs                                   []string
}

// ParseNotes accepts a JSON array of notes, a single note object, an object
// with a "notes" array, or an object mapping ids to notes.
func ParseNotes(data []byte) ([]Note, []ParseIssue) {
	trim := bytes.TrimSpace(data)
	if len(trim) == 0 {
		return nil, nil
	}
	var raws []json.RawMessage
	var ids []string
	switch trim[0] {
	case '[':
		if err := json.Unmarshal(trim, &raws); err != nil {
			return nil, []ParseIssue{{0, "invalid JSON array: " + err.Error()}}
		}
		ids = make([]string, len(raws))
	case '{':
		var m map[string]json.RawMessage
		if err := json.Unmarshal(trim, &m); err != nil {
			return nil, []ParseIssue{{0, "invalid JSON object: " + err.Error()}}
		}
		if arr, ok := m["notes"]; ok && len(m) == 1 {
			if err := json.Unmarshal(arr, &raws); err != nil {
				return nil, []ParseIssue{{0, "\"notes\" is not an array"}}
			}
			ids = make([]string, len(raws))
		} else if looksLikeNote(m) {
			raws, ids = []json.RawMessage{trim}, []string{""}
		} else {
			for _, k := range sortedKeys(m) {
				raws = append(raws, m[k])
				ids = append(ids, k)
			}
		}
	default:
		return nil, []ParseIssue{{0, "notes must be a JSON object or array"}}
	}
	var notes []Note
	var issues []ParseIssue
	for i, raw := range raws {
		var m map[string]json.RawMessage
		if err := json.Unmarshal(raw, &m); err != nil || m == nil {
			issues = append(issues, ParseIssue{i + 1, fmt.Sprintf("note#%d is not a JSON object", i+1)})
			continue
		}
		n := Note{}
		get := func(k string) string { v, _ := flexString(m[k]); return v }
		n.ID, n.Kind, n.Title = get("id"), get("kind"), get("title")
		n.Status, n.Summary, n.Body = get("status"), get("summary"), get("body")
		n.Refs, _ = flexList(m["refs"])
		if n.ID == "" {
			n.ID = ids[i]
		}
		if n.ID == "" {
			n.ID = fmt.Sprintf("note#%d", i+1)
		}
		notes = append(notes, n)
	}
	return notes, issues
}

func looksLikeNote(m map[string]json.RawMessage) bool {
	for _, k := range []string{"id", "title", "kind", "status", "refs"} {
		if _, ok := m[k]; ok {
			return true
		}
	}
	return false
}

// Rejected reports whether the note status is REJECTED (case-insensitive).
func (n Note) Rejected() bool { return strings.EqualFold(strings.TrimSpace(n.Status), "REJECTED") }

func sortedKeys(m map[string]json.RawMessage) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}
