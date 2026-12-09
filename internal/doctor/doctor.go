package doctor

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
)

type Check struct {
	Name    string `json:"name"`
	Present bool   `json:"present"`
	Value   string `json:"value,omitempty"`
	Details string `json:"details,omitempty"`
}

type Report struct {
	Version         string   `json:"version"`
	GOOS            string   `json:"goos"`
	Architecture    string   `json:"architecture"`
	Android         bool     `json:"android"`
	Termux          bool     `json:"termux"`
	TermuxPrefix    string   `json:"termux_prefix,omitempty"`
	Home            string   `json:"home,omitempty"`
	MemoryTotal     string   `json:"memory_total,omitempty"`
	MemoryAvailable string   `json:"memory_available,omitempty"`
	DiskFree        string   `json:"disk_free,omitempty"`
	Checks          []Check  `json:"checks"`
	Notes           []string `json:"notes"`
}

var commands = []string{
	"pkg", "apt", "git", "curl", "wget", "proot", "proot-distro",
	"qemu-system-aarch64", "qemu-system-x86_64", "docker",
	"node", "npm", "go", "python", "ssh", "termux-wake-lock",
}

func Run() Report {
	prefix := os.Getenv("PREFIX")
	home, _ := os.UserHomeDir()
	_, err := os.Stat("/system/build.prop")
	android := err == nil || os.Getenv("ANDROID_ROOT") != ""

	r := Report{
		Version:      "0.1.0",
		GOOS:         runtime.GOOS,
		Architecture: runtime.GOARCH,
		Android:      android,
		Termux:       strings.Contains(prefix, "/com.termux/"),
		TermuxPrefix: prefix,
		Home:         home,
		Checks:       []Check{},
		Notes: []string{
			"Read-only checks: no packages are installed and no services are started.",
			"A detected executable does not prove that its service is running.",
			"Compatibility must be tested per app and device; universal compatibility is not assumed.",
		},
	}
	r.MemoryTotal, r.MemoryAvailable = memoryInfo()
	if home != "" {
		r.DiskFree = diskFree(home)
	}
	for _, name := range commands {
		path, err := exec.LookPath(name)
		check := Check{Name: name, Present: err == nil}
		if err == nil {
			check.Value = path
		} else {
			check.Details = "not found in PATH"
		}
		r.Checks = append(r.Checks, check)
	}
	return r
}

func Print(w io.Writer, r Report) {
	fmt.Fprintf(w, "Termux Community Bridge %s\n", r.Version)
	fmt.Fprintf(w, "Platform: %s/%s | Android: %t | Termux: %t\n", r.GOOS, r.Architecture, r.Android, r.Termux)
	if r.TermuxPrefix != "" {
		fmt.Fprintf(w, "PREFIX: %s\n", r.TermuxPrefix)
	}
	if r.Home != "" {
		fmt.Fprintf(w, "HOME: %s\n", r.Home)
	}
	if r.MemoryTotal != "" {
		fmt.Fprintf(w, "Memory: %s total | %s available\n", r.MemoryTotal, r.MemoryAvailable)
	}
	if r.DiskFree != "" {
		fmt.Fprintf(w, "Disk free: %s\n", r.DiskFree)
	}
	fmt.Fprintln(w, "\nCommands:")
	for _, check := range r.Checks {
		status := "missing"
		if check.Present {
			status = "found"
		}
		fmt.Fprintf(w, "  %-24s %s", check.Name, status)
		if check.Value != "" {
			fmt.Fprintf(w, " (%s)", check.Value)
		}
		fmt.Fprintln(w)
	}
	fmt.Fprintln(w, "\nNotes:")
	for _, note := range r.Notes {
		fmt.Fprintf(w, "  - %s\n", note)
	}
}

func memoryInfo() (string, string) {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return "", ""
	}
	values := map[string]string{}
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 2 && (fields[0] == "MemTotal:" || fields[0] == "MemAvailable:") {
			if n, err := strconv.ParseInt(fields[1], 10, 64); err == nil {
				values[fields[0]] = formatBytes(n * 1024)
			}
		}
	}
	return values["MemTotal:"], values["MemAvailable:"]
}

func diskFree(path string) string {
	abs, err := filepath.Abs(path)
	if err != nil {
		return ""
	}
	var stat syscall.Statfs_t
	if err := syscall.Statfs(abs, &stat); err != nil {
		return ""
	}
	return formatBytes(int64(stat.Bavail) * int64(stat.Bsize))
}

func formatBytes(n int64) string {
	if n < 0 {
		return "unknown"
	}
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for value := n / unit; value >= unit; value /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(n)/float64(div), "KMGTPE"[exp])
}
