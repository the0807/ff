// Package tools finds the optional external programs ff can use.
package tools

import "strings"

// Set holds the name of each program that was found, or "" if it is missing.
type Set struct {
	Fd, Rg, Bat, Eza, Tree, Code string
}

// Detect looks up every supported program with look, usually exec.LookPath.
func Detect(look func(string) (string, error)) Set {
	first := func(names ...string) string {
		for _, name := range names {
			if _, err := look(name); err == nil {
				return name
			}
		}
		return ""
	}
	return Set{
		Fd:   first("fd", "fdfind"),
		Rg:   first("rg"),
		Bat:  first("batcat", "bat"),
		Eza:  first("eza"),
		Tree: first("tree"),
		Code: first("code"),
	}
}

// SafePath keeps a path that starts with "-" from being read as an option.
func SafePath(p string) string {
	if strings.HasPrefix(p, "-") {
		return "./" + p
	}
	return p
}
