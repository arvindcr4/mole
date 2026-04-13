package clean

import (
	"os"
	"path/filepath"
)

func collectUserCache() []CleanItem {
	home, _ := os.UserHomeDir()
	cacheDir := filepath.Join(home, ".cache")

	var items []CleanItem

	// Walk top-level cache dirs, skip known browser/devtool dirs handled elsewhere
	skipDirs := map[string]bool{
		"google-chrome":     true,
		"chromium":          true,
		"mozilla":           true,
		"BraveSoftware":     true,
		"microsoft-edge":    true,
		"vivaldi":           true,
		"opera":             true,
		"pip":               true,
		"go-build":          true,
		"yarn":              true,
		"JetBrains":         true,
		"bazel":             true,
		"deno":              true,
		"zig":               true,
		"uv":                true,
		"ruff":              true,
		"mypy":              true,
		"poetry":            true,
		"huggingface":       true,
		"torch":             true,
		"wandb":             true,
		"composer":          true,
		"fontconfig":        true, // handled in thumbnails
		"thumbnails":        true, // handled in thumbnails
		"mesa_shader_cache": true,
	}

	entries, err := os.ReadDir(cacheDir)
	if err != nil {
		return items
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		if skipDirs[entry.Name()] {
			continue
		}
		path := filepath.Join(cacheDir, entry.Name())
		size := dirSize(path)
		if size > 1024*1024 { // only report >1MB cache dirs
			items = append(items, CleanItem{
				Path:        path,
				Size:        size,
				Description: entry.Name(),
			})
		}
	}

	// Shell history/temp files
	shellFiles := []string{
		filepath.Join(home, ".bash_history"),
		filepath.Join(home, ".zsh_sessions"),
		filepath.Join(home, ".lesshst"),
		filepath.Join(home, ".wget-hsts"),
		filepath.Join(home, ".viminfo.tmp"),
	}
	for _, f := range shellFiles {
		if info, err := os.Stat(f); err == nil && !info.IsDir() && info.Size() > 0 {
			items = append(items, CleanItem{
				Path:        f,
				Size:        info.Size(),
				Description: filepath.Base(f),
			})
		}
	}

	return items
}

func collectThumbnails() []CleanItem {
	paths := []string{
		"~/.cache/thumbnails",
		"~/.cache/fontconfig",
		"~/.cache/mesa_shader_cache",
		"~/.local/share/recently-used.xbel",

		// Windows
		"~/AppData/Local/Microsoft/Windows/Explorer/thumbcache_*.db",
		"~/AppData/Local/Temp",
	}

	return collectPaths(paths, "")
}

func collectTrash() []CleanItem {
	paths := []string{
		"~/.local/share/Trash/files",
		"~/.local/share/Trash/info",

		// Windows recycle bin — not easily accessible, skip
	}

	return collectPaths(paths, "Trash")
}
