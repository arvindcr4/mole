package analyze

import (
	"os"
	"path/filepath"
	"sort"
	"sync"
	"sync/atomic"
)

type Entry struct {
	Path    string
	Size    int64
	IsDir   bool
	Percent float64
}

type ScanResult struct {
	Root       string
	TotalSize  int64
	TotalFiles int64
	Entries    []Entry
}

type Scanner struct {
	filesScanned atomic.Int64
	dirsScanned  atomic.Int64
	bytesScanned atomic.Int64
	currentPath  atomic.Value
}

func NewScanner() *Scanner {
	s := &Scanner{}
	s.currentPath.Store("")
	return s
}

func (s *Scanner) Scan(root string) ScanResult {
	result := ScanResult{Root: root}

	// First pass: get top-level entries with sizes
	dirEntries, err := os.ReadDir(root)
	if err != nil {
		return result
	}

	type sizedEntry struct {
		name  string
		path  string
		size  int64
		isDir bool
	}

	var (
		mu      sync.Mutex
		entries []sizedEntry
		wg      sync.WaitGroup
	)

	sem := make(chan struct{}, 8) // limit concurrency

	for _, de := range dirEntries {
		name := de.Name()
		path := filepath.Join(root, name)

		wg.Add(1)
		go func(name, path string, isDir bool) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			s.currentPath.Store(path)

			var size int64
			if isDir {
				s.dirsScanned.Add(1)
				size = s.calcDirSize(path)
			} else {
				s.filesScanned.Add(1)
				if info, err := os.Lstat(path); err == nil {
					size = info.Size()
				}
			}
			s.bytesScanned.Add(size)

			mu.Lock()
			entries = append(entries, sizedEntry{
				name:  name,
				path:  path,
				size:  size,
				isDir: isDir,
			})
			mu.Unlock()
		}(name, path, de.IsDir())
	}

	wg.Wait()

	// Sort by size descending
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].size > entries[j].size
	})

	// Calculate total
	for _, e := range entries {
		result.TotalSize += e.size
	}
	result.TotalFiles = s.filesScanned.Load()

	// Convert to Entry with percentages
	for _, e := range entries {
		pct := 0.0
		if result.TotalSize > 0 {
			pct = float64(e.size) / float64(result.TotalSize) * 100
		}
		result.Entries = append(result.Entries, Entry{
			Path:    e.path,
			Size:    e.size,
			IsDir:   e.isDir,
			Percent: pct,
		})
	}

	return result
}

func (s *Scanner) calcDirSize(path string) int64 {
	var size int64
	filepath.Walk(path, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() {
			s.dirsScanned.Add(1)
		} else {
			s.filesScanned.Add(1)
			size += info.Size()
		}
		return nil
	})
	return size
}

func (s *Scanner) FilesScanned() int64 { return s.filesScanned.Load() }
func (s *Scanner) DirsScanned() int64  { return s.dirsScanned.Load() }
func (s *Scanner) BytesScanned() int64 { return s.bytesScanned.Load() }
func (s *Scanner) CurrentPath() string {
	v := s.currentPath.Load()
	if v == nil {
		return ""
	}
	return v.(string)
}
