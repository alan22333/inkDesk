// Package platform holds the small OS differences InkDesk needs: locating
// Node.js, the system trash and a few path helpers. Everything else stays
// portable Go so the service layer never branches on the operating system.
package platform

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
)

// FindNode locates the node executable. Apps launched from a desktop launcher
// (macOS Finder, Windows Start menu, Linux .desktop) often do not inherit the
// shell PATH, so common install locations for each OS are tried as well.
func FindNode() (string, error) {
	if p, err := exec.LookPath("node"); err == nil {
		return p, nil
	}
	home, _ := os.UserHomeDir()
	for _, c := range nodeCandidates(home) {
		if c == "" {
			continue
		}
		if fi, err := os.Stat(c); err == nil && !fi.IsDir() {
			return c, nil
		}
	}
	return "", errors.New("Node.js was not found. Install Node.js from https://nodejs.org and reopen InkDesk" + nodeHelp())
}

// globLatest returns the most recently installed match for a glob pattern
// (for example nvm/fnm version directories), or "" when nothing matches.
func globLatest(pattern string) string {
	matches, _ := filepath.Glob(pattern)
	if len(matches) == 0 {
		return ""
	}
	sort.Slice(matches, func(i, j int) bool {
		fi, ei := os.Stat(matches[i])
		fj, ej := os.Stat(matches[j])
		if ei != nil || ej != nil {
			return matches[i] < matches[j]
		}
		if !fi.ModTime().Equal(fj.ModTime()) {
			return fi.ModTime().Before(fj.ModTime())
		}
		return matches[i] < matches[j]
	})
	return matches[len(matches)-1]
}
