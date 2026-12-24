//go:build darwin

package platform

import "path/filepath"

func nodeCandidates(home string) []string {
	c := []string{"/opt/homebrew/bin/node", "/usr/local/bin/node"}
	if home == "" {
		return c
	}
	return append(c,
		filepath.Join(home, ".volta", "bin", "node"),
		filepath.Join(home, ".local", "bin", "node"),
		filepath.Join(home, "n", "bin", "node"),
		filepath.Join(home, ".asdf", "installs", "nodejs", "*", "bin", "node"),
		filepath.Join(home, ".local", "share", "mise", "installs", "node", "*", "bin", "node"),
		globLatest(filepath.Join(home, ".nvm", "versions", "node", "*", "bin", "node")),
		globLatest(filepath.Join(home, ".fnm", "node-versions", "*", "installation", "bin", "node")),
	)
}

func nodeHelp() string { return " (Homebrew: brew install node)." }

func commonBinDirs() []string {
	return []string{"/opt/homebrew/bin", "/usr/local/bin", "/usr/bin"}
}
