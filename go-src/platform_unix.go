//go:build !windows

package main

import (
	"os"
	"os/exec"
	"runtime"
)

const exeSuffix = ""

func mihomoCandidates() []string {
	if runtime.GOOS != "darwin" {
		return nil
	}
	var out []string
	appRoots := []string{"/Applications"}
	if home, err := os.UserHomeDir(); err == nil {
		appRoots = append(appRoots, home+"/Applications")
	}
	for _, root := range appRoots {
		out = append(out,
			root+"/Clash Verge.app/Contents/MacOS/verge-mihomo",
			root+"/Clash Verge.app/Contents/MacOS/verge-mihomo-alpha",
			root+"/Clash Party.app/Contents/Resources/sidecar/mihomo",
			root+"/Clash Party.app/Contents/Resources/sidecar/mihomo-alpha",
			root+"/Mihomo Party.app/Contents/Resources/sidecar/mihomo",
			root+"/Mihomo Party.app/Contents/Resources/sidecar/mihomo-alpha",
		)
	}
	return out
}

// extraBinDirs covers package-manager locations that are missing from $PATH
// when the app is launched outside a login shell.
func extraBinDirs() []string {
	return []string{"/opt/homebrew/bin", "/usr/local/bin"}
}

func hideWindow(cmd *exec.Cmd) {}

func enableHighDPI() {}

func opener() string {
	if runtime.GOOS == "darwin" {
		return "open"
	}
	return "xdg-open"
}

func openBrowser(targetURL string) {
	_ = exec.Command(opener(), targetURL).Start()
}

func openPath(dir string) {
	_ = exec.Command(opener(), dir).Start()
}
