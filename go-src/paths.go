package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
)

// exeDir returns the directory containing the running executable.
func exeDir() string {
	if p, err := os.Executable(); err == nil {
		if rp, err := filepath.EvalSymlinks(p); err == nil {
			p = rp
		}
		return filepath.Dir(p)
	}
	d, _ := os.Getwd()
	return d
}

func isUnder(path, dir string) bool {
	if dir == "" {
		return false
	}
	if rd, err := filepath.EvalSymlinks(dir); err == nil {
		dir = rd
	}
	rel, err := filepath.Rel(dir, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func dirWritable(dir string) bool {
	f, err := os.CreateTemp(dir, ".clash-bench-probe-*")
	if err != nil {
		return false
	}
	name := f.Name()
	f.Close()
	_ = os.Remove(name)
	return true
}

// resolveAppDir picks where reports/, runtime/ and bin/ live. Normally that is
// next to the executable (portable layout). It falls back to the per-user
// config dir (e.g. ~/Library/Application Support/clash-bench on macOS) when the
// executable sits in a temp dir (`go run`), inside a macOS .app bundle, or in a
// read-only location.
func resolveAppDir() string {
	dir := exeDir()
	inBundle := strings.Contains(dir, ".app"+string(filepath.Separator)+"Contents")
	if !inBundle && !isUnder(dir, os.TempDir()) && dirWritable(dir) {
		return dir
	}
	if cfg, err := os.UserConfigDir(); err == nil {
		d := filepath.Join(cfg, "clash-bench")
		if err := os.MkdirAll(d, 0755); err == nil {
			return d
		}
	}
	return dir
}

// localBinDirs lists bin/ directories to search for bundled helper binaries:
// the app data bin/, the bin/ next to the executable and, inside a macOS .app
// bundle, Contents/Resources/bin.
func localBinDirs() []string {
	ed := exeDir()
	dirs := []string{binDir}
	for _, d := range []string{filepath.Join(ed, "bin"), filepath.Join(filepath.Dir(ed), "Resources", "bin")} {
		if d != binDir {
			dirs = append(dirs, d)
		}
	}
	return dirs
}

// findTool looks for a helper binary: $envVar, bundled bin/ dirs, platform
// specific install locations, well-known bin dirs, then $PATH.
func findTool(envVar, name string, platformCandidates []string) string {
	if v := strings.TrimSpace(os.Getenv(envVar)); v != "" {
		if _, err := os.Stat(v); err == nil {
			return v
		}
	}
	var candidates []string
	for _, d := range localBinDirs() {
		candidates = append(candidates, filepath.Join(d, name+exeSuffix))
	}
	candidates = append(candidates, platformCandidates...)
	// Apps launched from Finder get a minimal $PATH, so check common dirs explicitly.
	for _, d := range extraBinDirs() {
		candidates = append(candidates, filepath.Join(d, name+exeSuffix))
	}
	for _, p := range candidates {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p
		}
	}
	if p, err := exec.LookPath(name); err == nil {
		return p
	}
	return ""
}

func findMihomoBin() string {
	return findTool("MIHOMO_BIN", "mihomo", mihomoCandidates())
}

func findNexttraceBin() string {
	return findTool("NEXTTRACE_BIN", "nexttrace", nil)
}

// traceMaxHops is the highest TTL probed by runTracert.
const traceMaxHops = 18

// hopRes is a single raw traceroute probe result.
type hopRes struct {
	ip      string
	ms      *int
	reached bool
}

// finalizeHops trims raw per-TTL results at the first hop that reached the
// destination (or drops trailing '*' hops) and converts them into Hops.
func finalizeHops(raw []hopRes) []Hop {
	lastIdx := len(raw) - 1
	for i := range raw {
		if raw[i].reached {
			lastIdx = i
			break
		}
	}
	for lastIdx >= 0 && raw[lastIdx].ip == "*" {
		lastIdx--
	}
	if lastIdx < 0 {
		return nil
	}
	hops := make([]Hop, 0, lastIdx+1)
	for i := 0; i <= lastIdx; i++ {
		hops = append(hops, Hop{Hop: i + 1, IP: raw[i].ip, MS: raw[i].ms})
	}
	return hops
}

// Child processes (isolated mihomo instances) that must not outlive the app,
// e.g. when the window is closed in the middle of a benchmark.
var children sync.Map // *os.Process -> struct{}

func trackChild(p *os.Process)   { children.Store(p, struct{}{}) }
func untrackChild(p *os.Process) { children.Delete(p) }

// killChildren terminates every tracked child process and removes leftover
// temporary mihomo configs (they contain node credentials).
func killChildren() {
	children.Range(func(k, _ any) bool {
		p := k.(*os.Process)
		_ = p.Kill()
		_, _ = p.Wait()
		children.Delete(k)
		return true
	})
	removeTempConfigs()
}

// removeTempConfigs deletes runtime/tmp_*.yaml left behind by an interrupted run.
func removeTempConfigs() {
	if runtimeDir == "" {
		return
	}
	files, _ := filepath.Glob(filepath.Join(runtimeDir, "tmp_*.yaml"))
	for _, f := range files {
		_ = os.Remove(f)
	}
}
