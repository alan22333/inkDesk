//go:build linux

package platform

import "path/filepath"

func nodeCandidates(home string) []string {
	c := []string{"/usr/local/bin/node", "/usr/bin/node", "/home/linuxbrew/.linuxbrew/bin/node"}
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

func nodeHelp() string { return " (or your package manager, e.g. sudo apt install nodejs npm)." }

func commonBinDirs() []string {
	return []string{"/usr/local/bin", "/usr/bin", "/home/linuxbrew/.linuxbrew/bin", "/snap/bin"}
}
