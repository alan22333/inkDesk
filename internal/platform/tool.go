// Package platform holds the small OS differences InkDesk needs: locating
// Node.js, the system trash and a few path helpers. Everything else stays
// portable Go so the service layer never branches on the operating system.
package platform

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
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

// FindBinary locates an executable by name. It checks PATH first, then the
// given candidate paths or glob patterns (text after ~ is expanded against
// the user's home). This finds tools installed with Homebrew, asdf, gems etc.
// even when the app was launched without the shell PATH.
func FindBinary(name string, candidates ...string) (string, error) {
	if p, err := exec.LookPath(name); err == nil {
		return p, nil
	}
	home, _ := os.UserHomeDir()
	for _, pattern := range candidates {
		if pattern == "" {
			continue
		}
		if strings.HasPrefix(pattern, "~") && home != "" {
			pattern = filepath.Join(home, pattern[1:])
		}
		if strings.ContainsAny(pattern, "*?[") {
			matches, _ := filepath.Glob(pattern)
			sort.Slice(matches, func(i, j int) bool { return matches[i] > matches[j] })
			for _, m := range matches {
				if isExecutable(m) {
					return m, nil
				}
			}
			continue
		}
		if isExecutable(pattern) {
			return pattern, nil
		}
	}
	return "", fmt.Errorf("%s was not found in PATH or common install locations", name)
}

func isExecutable(p string) bool {
	fi, err := os.Stat(p)
	if err != nil || fi.IsDir() {
		return false
	}
	if fi.Mode()&0o111 != 0 {
		return true
	}
	return strings.HasSuffix(strings.ToLower(p), ".exe")
}

// CommonBinDirs lists typical places user-installed tools live on this OS.
func CommonBinDirs() []string {
	return commonBinDirs()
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
