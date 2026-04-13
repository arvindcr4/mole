package installer

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/dustin/go-humanize"
)

type Options struct {
	DryRun bool
}

type InstallerFile struct {
	Path string
	Size int64
	Name string
}

func Run(opts Options) ([]InstallerFile, error) {
	home, _ := os.UserHomeDir()

	searchDirs := []string{
		filepath.Join(home, "Downloads"),
		filepath.Join(home, "Desktop"),
		filepath.Join(home, "Documents"),
	}

	var extensions []string
	if runtime.GOOS == "windows" {
		extensions = []string{".msi", ".exe", ".zip", ".iso", ".cab"}
		searchDirs = append(searchDirs, filepath.Join(home, "AppData", "Local", "Temp"))
	} else {
		extensions = []string{
			".deb", ".rpm", ".AppImage", ".flatpakref",
			".tar.gz", ".tar.xz", ".tar.bz2", ".tar.zst",
			".zip", ".iso", ".img",
			".snap",
			".run", ".sh", ".bin",
		}
	}

	var files []InstallerFile

	for _, dir := range searchDirs {
		filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return nil
			}
			if info.IsDir() {
				// Don't recurse too deep
				rel, _ := filepath.Rel(dir, path)
				if strings.Count(rel, string(filepath.Separator)) > 2 {
					return filepath.SkipDir
				}
				return nil
			}

			name := strings.ToLower(info.Name())
			for _, ext := range extensions {
				if strings.HasSuffix(name, ext) {
					// Only report files > 1MB
					if info.Size() > 1024*1024 {
						files = append(files, InstallerFile{
							Path: path,
							Size: info.Size(),
							Name: info.Name(),
						})
					}
					break
				}
			}
			return nil
		})
	}

	if !opts.DryRun {
		for _, f := range files {
			os.Remove(f.Path)
		}
	}

	return files, nil
}

func PrintResults(files []InstallerFile, dryRun bool) {
	if dryRun {
		fmt.Println("  [DRY RUN] No files will be deleted.\n")
	}

	if len(files) == 0 {
		fmt.Println("  No installer files found.")
		return
	}

	var total int64
	for _, f := range files {
		rel := shortenPath(f.Path)
		fmt.Printf("  %-55s %s\n", rel, humanize.Bytes(uint64(f.Size)))
		total += f.Size
	}

	fmt.Println()
	label := "Removed"
	if dryRun {
		label = "Would remove"
	}
	fmt.Printf("  %s: %d files, %s total\n", label, len(files), humanize.Bytes(uint64(total)))
}

func shortenPath(path string) string {
	home, _ := os.UserHomeDir()
	if strings.HasPrefix(path, home) {
		return "~" + path[len(home):]
	}
	return path
}
