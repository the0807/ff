// Package tools finds the external programs ff uses.
package tools

import (
	"os"
	"path/filepath"
	"strings"
)

// Set holds the name or path of each program that was found, or "" if it is
// missing.
type Set struct {
	Fd, Rg, Bat, Eza, Tree, Code string
}

// Detect looks up every supported program with look, usually exec.LookPath.
// Programs that are not installed come from bin, where ff keeps its own.
func Detect(look func(string) (string, error), bin string) Set {
	first := func(names ...string) string {
		for _, name := range names {
			if _, err := look(name); err == nil {
				return name
			}
		}
		return ""
	}
	bundled := func(installed, name string) string {
		path := filepath.Join(bin, name)
		if _, err := os.Stat(path); installed == "" && err == nil {
			return path
		}
		return installed
	}
	return Set{
		Fd:   bundled(first("fd", "fdfind"), "fd"),
		Rg:   bundled(first("rg"), "rg"),
		Bat:  bundled(first("batcat", "bat"), "bat"),
		Eza:  bundled(first("eza"), "eza"),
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
