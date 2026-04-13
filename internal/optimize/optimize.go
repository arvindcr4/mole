package optimize

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"
)

type Task struct {
	Name        string
	Description string
	Command     string
	Args        []string
	Sudo        bool
}

type Options struct {
	DryRun bool
}

type Result struct {
	Task    Task
	Success bool
	Output  string
	Error   string
}

func GetTasks() []Task {
	if runtime.GOOS == "windows" {
		return windowsTasks()
	}
	return linuxTasks()
}

func linuxTasks() []Task {
	return []Task{
		{
			Name:        "Flush DNS Cache",
			Description: "Clear the system DNS resolver cache",
			Command:     "resolvectl",
			Args:        []string{"flush-caches"},
			Sudo:        true,
		},
		{
			Name:        "Trim SSD",
			Description: "Run TRIM on all mounted filesystems",
			Command:     "fstrim",
			Args:        []string{"-av"},
			Sudo:        true,
		},
		{
			Name:        "Vacuum Journal Logs",
			Description: "Reduce systemd journal to 500MB",
			Command:     "journalctl",
			Args:        []string{"--vacuum-size=500M"},
			Sudo:        true,
		},
		{
			Name:        "Rebuild Font Cache",
			Description: "Regenerate the font configuration cache",
			Command:     "fc-cache",
			Args:        []string{"-fv"},
			Sudo:        false,
		},
		{
			Name:        "Clear Page Cache",
			Description: "Drop kernel page cache to free memory",
			Command:     "sh",
			Args:        []string{"-c", "sync && echo 1 > /proc/sys/vm/drop_caches"},
			Sudo:        true,
		},
		{
			Name:        "Clean Temp Files",
			Description: "Run systemd tmpfiles cleanup rules",
			Command:     "systemd-tmpfiles",
			Args:        []string{"--clean"},
			Sudo:        true,
		},
		{
			Name:        "Reset Failed Services",
			Description: "Clear systemd failed unit states",
			Command:     "systemctl",
			Args:        []string{"reset-failed"},
			Sudo:        true,
		},
	}
}

func windowsTasks() []Task {
	return []Task{
		{
			Name:        "Flush DNS Cache",
			Description: "Clear the Windows DNS resolver cache",
			Command:     "ipconfig",
			Args:        []string{"/flushdns"},
			Sudo:        false,
		},
		{
			Name:        "Disk Cleanup",
			Description: "Run Windows built-in disk cleanup",
			Command:     "cleanmgr",
			Args:        []string{"/sagerun:1"},
			Sudo:        false,
		},
		{
			Name:        "Rebuild Icon Cache",
			Description: "Delete and rebuild the icon cache database",
			Command:     "cmd",
			Args:        []string{"/c", "ie4uinit.exe -show"},
			Sudo:        false,
		},
		{
			Name:        "Clear Windows Temp",
			Description: "Remove temporary files from Windows temp directory",
			Command:     "cmd",
			Args:        []string{"/c", "del /q/f/s %TEMP%\\*"},
			Sudo:        false,
		},
		{
			Name:        "Optimize Drives",
			Description: "Defragment/TRIM drives",
			Command:     "defrag",
			Args:        []string{"C:", "/O"},
			Sudo:        true,
		},
		{
			Name:        "Reset Network",
			Description: "Reset Winsock and IP stack",
			Command:     "netsh",
			Args:        []string{"winsock", "reset"},
			Sudo:        true,
		},
	}
}

func Run(opts Options) []Result {
	tasks := GetTasks()
	var results []Result

	for _, task := range tasks {
		if opts.DryRun {
			results = append(results, Result{
				Task:    task,
				Success: true,
				Output:  "[dry run] would execute",
			})
			continue
		}

		cmd := task.Command
		args := task.Args
		if task.Sudo && runtime.GOOS == "linux" {
			args = append([]string{cmd}, args...)
			cmd = "sudo"
		}

		out, err := exec.Command(cmd, args...).CombinedOutput()
		r := Result{Task: task, Output: strings.TrimSpace(string(out))}
		if err != nil {
			r.Success = false
			r.Error = err.Error()
		} else {
			r.Success = true
		}
		results = append(results, r)
	}

	return results
}

func PrintResults(results []Result, dryRun bool) {
	if dryRun {
		fmt.Println("  [DRY RUN] No changes will be made.\n")
	}

	for _, r := range results {
		icon := "+"
		if !r.Success {
			icon = "x"
		}
		if dryRun {
			icon = "-"
		}
		fmt.Printf("  [%s] %s\n", icon, r.Task.Name)
		fmt.Printf("      %s\n", r.Task.Description)
		if r.Error != "" {
			fmt.Printf("      Error: %s\n", r.Error)
		}
	}

	passed := 0
	for _, r := range results {
		if r.Success {
			passed++
		}
	}
	fmt.Printf("\n  %d/%d tasks completed\n", passed, len(results))
}
