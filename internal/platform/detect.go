package platform

import "runtime"

type OS int

const (
	Linux OS = iota
	Windows
	Unknown
)

func Detect() OS {
	switch runtime.GOOS {
	case "linux":
		return Linux
	case "windows":
		return Windows
	default:
		return Unknown
	}
}

func IsLinux() bool   { return runtime.GOOS == "linux" }
func IsWindows() bool { return runtime.GOOS == "windows" }
