//go:build linux

package platform

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type PackageManager int

const (
	PMNone PackageManager = iota
	PMApt
	PMDnf
	PMPacman
	PMZypper
)

func DetectPackageManager() PackageManager {
	if _, err := exec.LookPath("apt"); err == nil {
		return PMApt
	}
	if _, err := exec.LookPath("dnf"); err == nil {
		return PMDnf
	}
	if _, err := exec.LookPath("pacman"); err == nil {
		return PMPacman
	}
	if _, err := exec.LookPath("zypper"); err == nil {
		return PMZypper
	}
	return PMNone
}

func (pm PackageManager) String() string {
	switch pm {
	case PMApt:
		return "apt"
	case PMDnf:
		return "dnf"
	case PMPacman:
		return "pacman"
	case PMZypper:
		return "zypper"
	default:
		return "unknown"
	}
}

func HasSnap() bool {
	_, err := exec.LookPath("snap")
	return err == nil
}

func HasFlatpak() bool {
	_, err := exec.LookPath("flatpak")
	return err == nil
}

func HomeDir() string {
	h, _ := os.UserHomeDir()
	return h
}

func CacheDir() string {
	return filepath.Join(HomeDir(), ".cache")
}

func ConfigDir() string {
	return filepath.Join(HomeDir(), ".config")
}

func DataDir() string {
	return filepath.Join(HomeDir(), ".local", "share")
}

func TrashDir() string {
	return filepath.Join(DataDir(), "Trash")
}

func DistroName() string {
	data, err := os.ReadFile("/etc/os-release")
	if err != nil {
		return "Linux"
	}
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "PRETTY_NAME=") {
			name := strings.TrimPrefix(line, "PRETTY_NAME=")
			return strings.Trim(name, "\"")
		}
	}
	return "Linux"
}
