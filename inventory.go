package main

import (
	"sort"
	"strings"
)

// Host is one [hosts.NAME] entry from inventory.toml.
type Host struct {
	Name   string `json:"name"`
	Status string `json:"status,omitempty"`
	Arch   string `json:"arch,omitempty"`
	Role   string `json:"role,omitempty"`
}

// ParseInventory is a small tolerant TOML reader. It only understands
// [hosts.NAME] headers (NAME may be quoted) and the status, arch and role
// string keys inside them. Everything else is ignored.
func ParseInventory(data string) []Host {
	var hosts []Host
	cur := -1
	for _, line := range strings.Split(data, "\n") {
		line = strings.TrimSpace(stripComment(line))
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "[") {
			cur = -1
			if strings.HasPrefix(line, "[[") || !strings.HasSuffix(line, "]") {
				continue
			}
			header := strings.TrimSpace(line[1 : len(line)-1])
			if rest, ok := strings.CutPrefix(header, "hosts."); ok {
				name := unquote(strings.TrimSpace(rest))
				if name != "" {
					hosts = append(hosts, Host{Name: name})
					cur = len(hosts) - 1
				}
			}
			continue
		}
		if cur < 0 {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k, v = unquote(strings.TrimSpace(k)), unquote(strings.TrimSpace(v))
		switch k {
		case "status":
			hosts[cur].Status = v
		case "arch":
			hosts[cur].Arch = v
		case "role":
			hosts[cur].Role = v
		}
	}
	sort.SliceStable(hosts, func(i, j int) bool { return hosts[i].Name < hosts[j].Name })
	return hosts
}

// stripComment removes a trailing # comment that is outside quotes.
func stripComment(s string) string {
	var q byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case q != 0:
			if c == '\\' && q == '"' {
				i++
			} else if c == q {
				q = 0
			}
		case c == '"' || c == '\'':
			q = c
		case c == '#':
			return s[:i]
		}
	}
	return s
}

func unquote(s string) string {
	if len(s) >= 2 && (s[0] == '"' && s[len(s)-1] == '"' || s[0] == '\'' && s[len(s)-1] == '\'') {
		return s[1 : len(s)-1]
	}
	return s
}
