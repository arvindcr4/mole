package purge

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/dustin/go-humanize"
)

type Options struct {
	DryRun bool
	Paths  []string
}

type PurgeItem struct {
	ProjectRoot string
	DirName     string
	Path        string
	Size        int64
}

// Directories that are safe to delete (build artifacts / dependency dirs)
var purgeTargets = map[string]bool{
	"node_modules":   true,
	"target":         true, // Rust/Java
	"build":          true,
	"dist":           true,
	".next":          true,
	".nuxt":          true,
	".output":        true,
	"venv":           true,
	".venv":          true,
	"__pycache__":    true,
	".pytest_cache":  true,
	".mypy_cache":    true,
	".tox":           true,
	".nox":           true,
	".ruff_cache":    true,
	".gradle":        true,
	".turbo":         true,
	".parcel-cache":  true,
	".dart_tool":     true,
	".zig-cache":     true,
	"zig-out":        true,
	".angular":       true,
	".svelte-kit":    true,
	".astro":         true,
	"coverage":       true,
	"DerivedData":    true,
	".cxx":           true,
	".expo":          true,
	".build":         true,
	"obj":            true,
	"bin":            true, // .NET
	"Pods":           true,
}

// Files that indicate a project root
var projectIndicators = map[string]bool{
	"package.json":     true,
	"Cargo.toml":       true,
	"go.mod":           true,
	"pyproject.toml":   true,
	"requirements.txt": true,
	"pom.xml":          true,
	"build.gradle":     true,
	"build.gradle.kts": true,
	"Gemfile":          true,
	"composer.json":    true,
	"pubspec.yaml":     true,
	"Makefile":         true,
	"CMakeLists.txt":   true,
	"build.zig":        true,
	".git":             true,
}

func DefaultSearchPaths() []string {
	home, _ := os.UserHomeDir()
	candidates := []string{
		"Projects", "projects", "GitHub", "github",
		"Code", "code", "dev", "Development",
		"Workspace", "workspace", "Repos", "repos",
		"src", "www",
	}
	var paths []string
	for _, c := range candidates {
		p := filepath.Join(home, c)
		if info, err := os.Stat(p); err == nil && info.IsDir() {
			paths = append(paths, p)
		}
	}
	if len(paths) == 0 {
		paths = append(paths, home)
	}
	return paths
}

func Run(opts Options) ([]PurgeItem, error) {
	searchPaths := opts.Paths
	if len(searchPaths) == 0 {
		searchPaths = DefaultSearchPaths()
	}

	var items []PurgeItem

	for _, root := range searchPaths {
		filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return nil
			}
			if !info.IsDir() {
				return nil
			}

			name := info.Name()

			// Skip hidden dirs that aren't targets
			if strings.HasPrefix(name, ".") && !purgeTargets[name] {
				return filepath.SkipDir
			}

			if purgeTargets[name] {
				// Verify this is inside a project (parent has a project indicator)
				parent := filepath.Dir(path)
				isProject := false
				for indicator := range projectIndicators {
					if _, err := os.Stat(filepath.Join(parent, indicator)); err == nil {
						isProject = true
						break
					}
				}

				// Guard: don't delete `bin` or `build` unless it's clearly a project artifact
				if (name == "bin" || name == "build" || name == "obj") && !isProject {
					return filepath.SkipDir
				}

				size := dirSizeFast(path)
				if size > 0 {
					items = append(items, PurgeItem{
						ProjectRoot: parent,
						DirName:     name,
						Path:        path,
						Size:        size,
					})
				}
				return filepath.SkipDir
			}

			return nil
		})
	}

	if !opts.DryRun {
		for _, item := range items {
			os.RemoveAll(item.Path)
		}
	}

	return items, nil
}

func PrintResults(items []PurgeItem, dryRun bool) {
	if dryRun {
		fmt.Println("  [DRY RUN] No files will be deleted.\n")
	}

	if len(items) == 0 {
		fmt.Println("  No build artifacts found.")
		return
	}

	var total int64
	for _, item := range items {
		rel := shortenPath(item.ProjectRoot)
		fmt.Printf("  %-45s %-20s %s\n", rel, item.DirName, humanize.Bytes(uint64(item.Size)))
		total += item.Size
	}

	fmt.Println()
	label := "Purged"
	if dryRun {
		label = "Would purge"
	}
	fmt.Printf("  %s: %d directories, %s total\n", label, len(items), humanize.Bytes(uint64(total)))
}

func dirSizeFast(path string) int64 {
	var size int64
	filepath.Walk(path, func(_ string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if !info.IsDir() {
			size += info.Size()
		}
		return nil
	})
	return size
}

func shortenPath(path string) string {
	home, _ := os.UserHomeDir()
	if strings.HasPrefix(path, home) {
		return "~" + path[len(home):]
	}
	return path
}
