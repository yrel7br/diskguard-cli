package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseArgsPathBeforeFlag(t *testing.T) {
	cfg, err := parseArgs([]string{"/var", "--max", "85"})
	if err != nil {
		t.Fatalf("parseArgs returned error: %v", err)
	}
	if cfg.path != "/var" {
		t.Fatalf("path = %q", cfg.path)
	}
	if cfg.max != 85 {
		t.Fatalf("max = %v", cfg.max)
	}
}

func TestParseArgsMaxEquals(t *testing.T) {
	cfg, err := parseArgs([]string{"/srv", "--max=91.5"})
	if err != nil {
		t.Fatalf("parseArgs returned error: %v", err)
	}
	if cfg.max != 91.5 {
		t.Fatalf("max = %v", cfg.max)
	}
}

func TestParseArgsDefaultMax(t *testing.T) {
	cfg, err := parseArgs([]string{"/"})
	if err != nil {
		t.Fatalf("parseArgs returned error: %v", err)
	}
	if cfg.max != 85 {
		t.Fatalf("default max = %v", cfg.max)
	}
}

func TestParseArgsRejectsBadMax(t *testing.T) {
	for _, raw := range []string{"0", "101", "abc"} {
		if _, err := parseArgs([]string{"/var", "--max", raw}); err == nil {
			t.Fatalf("parseArgs accepted max %q", raw)
		}
	}
}

func TestParseArgsRejectsExtraPath(t *testing.T) {
	if _, err := parseArgs([]string{"/var", "/tmp"}); err == nil {
		t.Fatal("parseArgs accepted two paths")
	}
}

func TestParseArgsHelpNeedsNoPath(t *testing.T) {
	cfg, err := parseArgs([]string{"--help"})
	if err != nil {
		t.Fatalf("parseArgs returned error: %v", err)
	}
	if !cfg.help {
		t.Fatal("help flag was not set")
	}
}

func TestParsePercentBounds(t *testing.T) {
	if _, err := parsePercent("0"); err == nil {
		t.Fatal("zero percent was accepted")
	}
	if _, err := parsePercent("100.1"); err == nil {
		t.Fatal("percent above 100 was accepted")
	}
	if value, err := parsePercent("100"); err != nil || value != 100 {
		t.Fatalf("100 percent returned %v, %v", value, err)
	}
}

func TestUsageForDirectory(t *testing.T) {
	u, err := usageFor(".")
	if err != nil {
		t.Fatalf("usageFor returned error: %v", err)
	}
	if u.total == 0 {
		t.Fatal("total capacity is zero")
	}
	if u.percent < 0 || u.percent > 100 {
		t.Fatalf("percent = %v", u.percent)
	}
}

func TestUsageForRejectsFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(path, []byte("data"), 0o600); err != nil {
		t.Fatalf("write temp file: %v", err)
	}
	if _, err := usageFor(path); err == nil {
		t.Fatal("usageFor accepted a regular file")
	}
}

func TestRunOverLimit(t *testing.T) {
	old := usageProbe
	usageProbe = func(string) (usage, error) {
		return usage{percent: 90.2}, nil
	}
	defer func() { usageProbe = old }()

	var stdout, stderr bytes.Buffer
	code := run([]string{"/var", "--max", "85"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("code = %d", code)
	}
	if !strings.Contains(stdout.String(), "90.2%") {
		t.Fatalf("stdout = %q", stdout.String())
	}
	if !strings.Contains(stdout.String(), "over limit") {
		t.Fatalf("stdout = %q", stdout.String())
	}
}

func TestRunWithinLimit(t *testing.T) {
	old := usageProbe
	usageProbe = func(string) (usage, error) {
		return usage{percent: 70}, nil
	}
	defer func() { usageProbe = old }()

	var stdout, stderr bytes.Buffer
	code := run([]string{"/var", "--max", "85"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("code = %d", code)
	}
	if !strings.Contains(stdout.String(), "70.0%") {
		t.Fatalf("stdout = %q", stdout.String())
	}
}

func TestRunProbeError(t *testing.T) {
	old := usageProbe
	usageProbe = func(string) (usage, error) {
		return usage{}, errors.New("probe failed")
	}
	defer func() { usageProbe = old }()

	var stdout, stderr bytes.Buffer
	code := run([]string{"/var"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("code = %d", code)
	}
	if !strings.Contains(stderr.String(), "probe failed") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}
