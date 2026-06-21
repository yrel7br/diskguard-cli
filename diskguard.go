package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"syscall"
)

type config struct {
	path string
	max  float64
	help bool
}

type usage struct {
	total   uint64
	free    uint64
	used    uint64
	percent float64
}

func parseArgs(args []string) (config, error) {
	cfg := config{max: 85}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--help" || arg == "-h":
			cfg.help = true
		case arg == "--max" || arg == "-max":
			if i+1 >= len(args) {
				return cfg, errors.New("--max needs a value")
			}
			i++
			value, err := parsePercent(args[i])
			if err != nil {
				return cfg, err
			}
			cfg.max = value
		case strings.HasPrefix(arg, "--max="):
			value, err := parsePercent(strings.TrimPrefix(arg, "--max="))
			if err != nil {
				return cfg, err
			}
			cfg.max = value
		case strings.HasPrefix(arg, "-"):
			return cfg, fmt.Errorf("unknown flag %q", arg)
		default:
			if cfg.path != "" {
				return cfg, fmt.Errorf("unexpected extra path %q", arg)
			}
			cfg.path = arg
		}
	}
	if cfg.help {
		return cfg, nil
	}
	if cfg.path == "" {
		return cfg, errors.New("path is required")
	}
	return cfg, nil
}

func parsePercent(raw string) (float64, error) {
	value, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid max %q", raw)
	}
	if value <= 0 || value > 100 {
		return 0, errors.New("max must be greater than 0 and at most 100")
	}
	return value, nil
}

func usageFor(path string) (usage, error) {
	info, err := os.Stat(path)
	if err != nil {
		return usage{}, err
	}
	if !info.IsDir() {
		return usage{}, fmt.Errorf("%s is not a directory", path)
	}
	var stat syscall.Statfs_t
	if err := syscall.Statfs(path, &stat); err != nil {
		return usage{}, err
	}
	blockSize := uint64(stat.Bsize)
	total := stat.Blocks * blockSize
	available := stat.Bavail * blockSize
	if total == 0 {
		return usage{}, errors.New("filesystem reports zero capacity")
	}
	if available > total {
		available = total
	}
	used := total - available
	percent := float64(used) / float64(total) * 100
	return usage{
		total:   total,
		free:    available,
		used:    used,
		percent: percent,
	}, nil
}
