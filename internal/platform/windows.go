//go:build windows

package platform

import (
	"os"
	"os/exec"
	"path/filepath"
)

type PackageManager int

const (
	PMNone PackageManager = iota
	PMWinget
	PMChoco
	PMScoop
)

func DetectPackageManager() PackageManager {
	if _, err := exec.LookPath("winget"); err == nil {
		return PMWinget
	}
	if _, err := exec.LookPath("choco"); err == nil {
		return PMChoco
	}
	if _, err := exec.LookPath("scoop"); err == nil {
		return PMScoop
	}
	return PMNone
}

func (pm PackageManager) String() string {
	switch pm {
	case PMWinget:
		return "winget"
	case PMChoco:
		return "choco"
	case PMScoop:
		return "scoop"
	default:
		return "unknown"
	}
}

func HasSnap() bool    { return false }
func HasFlatpak() bool { return false }

func HomeDir() string {
	h, _ := os.UserHomeDir()
	return h
}

func CacheDir() string {
	return filepath.Join(os.Getenv("LOCALAPPDATA"), "cache")
}

func ConfigDir() string {
	return os.Getenv("APPDATA")
}

func DataDir() string {
	return os.Getenv("LOCALAPPDATA")
}

func TrashDir() string {
	return filepath.Join(os.Getenv("SYSTEMDRIVE"), "$Recycle.Bin")
}

func DistroName() string {
	return "Windows"
}
