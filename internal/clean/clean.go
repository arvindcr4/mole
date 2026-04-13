package clean

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/dustin/go-humanize"
)

type CleanResult struct {
	Category string
	Items    []CleanItem
	Total    int64
}

type CleanItem struct {
	Path        string
	Size        int64
	Description string
}

type Options struct {
	DryRun bool
	JSON   bool
}

func Run(opts Options) ([]CleanResult, error) {
	var results []CleanResult

	categories := []struct {
		name string
		fn   func() []CleanItem
	}{
		{"User Cache", collectUserCache},
		{"Browser Cache", collectBrowserCache},
		{"Dev Tool Cache", collectDevToolCache},
		{"System Logs", collectSystemLogs},
		{"Thumbnails & Temp", collectThumbnails},
		{"Package Manager Cache", collectPackageManagerCache},
		{"Trash", collectTrash},
	}

	for _, cat := range categories {
		items := cat.fn()
		var total int64
		for _, item := range items {
			total += item.Size
		}
		if len(items) > 0 {
			results = append(results, CleanResult{
				Category: cat.name,
				Items:    items,
				Total:    total,
			})
		}
	}

	if !opts.DryRun {
		for _, r := range results {
			for _, item := range r.Items {
				os.RemoveAll(item.Path)
			}
		}
	}

	return results, nil
}

func PrintResults(results []CleanResult, dryRun bool) {
	if dryRun {
		fmt.Println("  [DRY RUN] No files will be deleted.\n")
	}

	var grandTotal int64
	for _, r := range results {
		if r.Total == 0 {
			continue
		}
		fmt.Printf("  %s  %s\n", r.Category, humanize.Bytes(uint64(r.Total)))
		for _, item := range r.Items {
			if item.Size > 0 {
				fmt.Printf("    %-50s %s\n", truncPath(item.Description, 50), humanize.Bytes(uint64(item.Size)))
			}
		}
		fmt.Println()
		grandTotal += r.Total
	}

	if grandTotal == 0 {
		fmt.Println("  System is clean! Nothing to remove.")
	} else {
		label := "Cleaned"
		if dryRun {
			label = "Would clean"
		}
		fmt.Printf("  %s: %s total\n", label, humanize.Bytes(uint64(grandTotal)))
	}
}

func truncPath(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return "..." + s[len(s)-max+3:]
}

func dirSize(path string) int64 {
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

func collectPaths(paths []string, desc string) []CleanItem {
	var items []CleanItem
	for _, p := range paths {
		expanded := expandHome(p)
		entries, err := filepath.Glob(expanded)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			info, err := os.Lstat(entry)
			if err != nil {
				continue
			}
			var size int64
			if info.IsDir() {
				size = dirSize(entry)
			} else {
				size = info.Size()
			}
			if size > 0 {
				label := desc
				if label == "" {
					label = filepath.Base(entry)
				}
				items = append(items, CleanItem{
					Path:        entry,
					Size:        size,
					Description: label,
				})
			}
		}
	}
	return items
}

func expandHome(path string) string {
	if strings.HasPrefix(path, "~/") {
		home, _ := os.UserHomeDir()
		return filepath.Join(home, path[2:])
	}
	return path
}
