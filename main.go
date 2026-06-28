package main

import (
	"fmt"
	"io"
	"os"
)

var usageProbe = usageFor

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	cfg, err := parseArgs(args)
	if err != nil {
		fmt.Fprintln(stderr, "diskguard:", err)
		return 2
	}
	if cfg.help {
		printUsage(stdout)
		return 0
	}
	u, err := usageProbe(cfg.path)
	if err != nil {
		fmt.Fprintln(stderr, "diskguard:", err)
		return 2
	}
	status := "limit"
	if u.percent > cfg.max {
		status = "over limit"
	}
	fmt.Fprintln(stdout, formatResult(cfg.path, u.percent, cfg.max, status))
	if status == "over limit" {
		return 1
	}
	return 0
}

func formatResult(path string, percent, max float64, status string) string {
	return fmt.Sprintf("%s %.1f%% used, %s %.0f%%", path, percent, status, max)
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "Usage: diskguard <path> [--max percent]")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "Exit codes:")
	fmt.Fprintln(w, "  0  usage is at or below the limit")
	fmt.Fprintln(w, "  1  usage exceeds the limit")
	fmt.Fprintln(w, "  2  invalid arguments or filesystem error")
}
