//go:build windows

package platform

import (
	"os"
	"path/filepath"
)

func nodeCandidates(home string) []string {
	var c []string
	add := func(parts ...string) { c = append(c, filepath.Join(parts...)) }
	if pf := os.Getenv("ProgramFiles"); pf != "" {
		add(pf, "nodejs", "node.exe")
	}
	if pf86 := os.Getenv("ProgramFiles(x86)"); pf86 != "" {
		add(pf86, "nodejs", "node.exe")
	}
	if local := os.Getenv("LOCALAPPDATA"); local != "" {
		add(local, "Programs", "nodejs", "node.exe")
		add(local, "Volta", "bin", "node.exe")
		c = append(c, globLatest(filepath.Join(local, "fnm_multishells", "*", "node.exe")))
	}
	if appData := os.Getenv("APPDATA"); appData != "" {
		c = append(c,
			globLatest(filepath.Join(appData, "nvm", "v*", "node.exe")),
			globLatest(filepath.Join(appData, "fnm", "node-versions", "*", "installation", "node.exe")),
		)
	}
	if home != "" {
		// Scoop installs shims under ~/scoop/shims.
		c = append(c, filepath.Join(home, "scoop", "shims", "node.exe"))
	}
	return c
}

func nodeHelp() string {
	return ". nvm-windows, Volta, fnm and Scoop installs are detected automatically."
}

func commonBinDirs() []string {
	return nil
}
