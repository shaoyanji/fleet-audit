package main

import (
	"fmt"
	"strings"
)

// Trigram is one row of the canonical Bagua table.
type Trigram struct {
	Glyph   string
	Name    string
	Bits    string
	Code    int
	Meaning string
	Act     string
	Guard   string
}

var trigrams = []Trigram{
	{"☰", "qian", "111", 7, "full-triad-oracle", "synthesize", "requires prior li or dui and NO active kan or xun"},
	{"☱", "dui", "110", 6, "structural-policy", "validate", "requires a target reference"},
	{"☲", "li", "101", 5, "evidenced-policy", "ground", "requires provenance (exact output, diff, sha or file:line)"},
	{"☳", "zhen", "100", 4, "policy-boundary", "act", "requires li or a recorded dry-run; blocked by kan"},
	{"☴", "xun", "011", 3, "typed-claim", "tension", "requires a typed blocker; blocks qian until cleared"},
	{"☵", "kan", "010", 2, "ontology-only", "uncertainty", "requires an explicit gap; blocks qian and zhen until cleared by li with proof or gen"},
	{"☶", "gen", "001", 1, "epistemic-only", "halt", "requires a stop reason"},
	{"☷", "kun", "000", 0, "ungrounded-prose", "eof", "out-of-band transport only; never a semantic claim"},
}

// precedence is the fan-in order, strongest (defensive) first.
var precedence = []string{"gen", "xun", "kan", "dui", "zhen", "li", "qian", "kun"}

// LookupTrigram finds a trigram by name or glyph (case-insensitive).
func LookupTrigram(s string) (Trigram, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	for _, t := range trigrams {
		if t.Name == s || t.Glyph == s {
			return t, true
		}
	}
	return Trigram{}, false
}

// Bagua is the JSON annotation object.
type Bagua struct {
	V            int    `json:"v"`
	Trigram      string `json:"trigram"`
	Bits         string `json:"bits"`
	Code         int    `json:"code"`
	Meaning      string `json:"meaning"`
	Act          string `json:"act"`
	EvidenceTier string `json:"evidence_tier"`
	EvidenceRank int    `json:"evidence_rank"`
	ParetoParity bool   `json:"pareto_parity"`
	Holds        bool   `json:"holds"`
	Byte         int    `json:"byte"`
}

// OracleByte implements code + evidence_rank*8 + parity*64 + holds*128.
func OracleByte(code, rank int, parity, holds bool) int {
	b := code + rank*8
	if parity {
		b += 64
	}
	if holds {
		b += 128
	}
	return b
}

// NewBagua builds the annotation for a trigram name. Unknown names fall back
// to kan (uncertainty). holds records whether the claim holds.
func NewBagua(name string, holds bool) Bagua {
	t, ok := LookupTrigram(name)
	if !ok {
		t, _ = LookupTrigram("kan")
	}
	return Bagua{
		V: 1, Trigram: t.Name, Bits: t.Bits, Code: t.Code, Meaning: t.Meaning, Act: t.Act,
		EvidenceTier: "eval", EvidenceRank: 0, ParetoParity: true, Holds: holds,
		Byte: OracleByte(t.Code, 0, true, holds),
	}
}

// Tag renders the greppable canonical tag.
func (b Bagua) Tag() string {
	return fmt.Sprintf("[bagua:%s:%s:%d:%s:%s]", b.Trigram, b.Bits, b.Code, b.Meaning, b.Act)
}

// Fold applies fan-in precedence (gen > xun > kan > dui > zhen > li > qian > kun)
// and returns the winning trigram name. Unknown names count as kan. An empty
// input returns "kun".
func Fold(names []string) string {
	best := len(precedence)
	for _, n := range names {
		n = strings.ToLower(n)
		idx := indexOf(precedence, n)
		if idx < 0 {
			idx = indexOf(precedence, "kan")
		}
		if idx < best {
			best = idx
		}
	}
	if best == len(precedence) {
		return "kun"
	}
	return precedence[best]
}

func indexOf(s []string, v string) int {
	for i, x := range s {
		if x == v {
			return i
		}
	}
	return -1
}
