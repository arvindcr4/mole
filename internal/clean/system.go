package clean

import (
	"os"
	"path/filepath"
	"strings"
	"time"
)

func collectSystemLogs() []CleanItem {
	var items []CleanItem

	// Systemd journal — report size but require sudo to clean
	journalPath := "/var/log/journal"
	if info, err := os.Stat(journalPath); err == nil && info.IsDir() {
		size := dirSize(journalPath)
		if size > 100*1024*1024 { // only report if >100MB
			items = append(items, CleanItem{
				Path:        journalPath,
				Size:        size,
				Description: "systemd journal (use: sudo journalctl --vacuum-size=500M)",
			})
		}
	}

	// Old rotated logs
	logDirs := []string{"/var/log"}
	cutoff := time.Now().Add(-7 * 24 * time.Hour)
	for _, dir := range logDirs {
		filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return nil
			}
			if info.IsDir() {
				return nil
			}
			name := info.Name()
			isOldLog := strings.HasSuffix(name, ".gz") ||
				strings.HasSuffix(name, ".old") ||
				strings.HasSuffix(name, ".1") ||
				strings.HasSuffix(name, ".2") ||
				strings.HasSuffix(name, ".3")
			if isOldLog && info.ModTime().Before(cutoff) {
				items = append(items, CleanItem{
					Path:        path,
					Size:        info.Size(),
					Description: "old log: " + name,
				})
			}
			return nil
		})
	}

	// Crash reports
	crashPaths := []string{
		"/var/crash",
		"/var/lib/systemd/coredump",
	}
	for _, p := range crashPaths {
		if info, err := os.Stat(p); err == nil && info.IsDir() {
			size := dirSize(p)
			if size > 0 {
				items = append(items, CleanItem{
					Path:        p,
					Size:        size,
					Description: "crash reports: " + filepath.Base(p),
				})
			}
		}
	}

	// Windows event logs are in %SystemRoot%\System32\winevt — skip for now
	// (requires admin and registry manipulation)

	return items
}

func collectPackageManagerCache() []CleanItem {
	paths := []string{
		// apt
		"/var/cache/apt/archives",
		// dnf
		"/var/cache/dnf",
		// pacman
		"/var/cache/pacman/pkg",
		// zypper
		"/var/cache/zypp",
		// snap old revisions
		"/var/lib/snapd/snaps",
		// flatpak
		"~/.local/share/flatpak/repo/tmp",

		// Windows package managers
		"~/AppData/Local/Temp/chocolatey",
		"~/scoop/cache",
	}

	return collectPaths(paths, "")
}
