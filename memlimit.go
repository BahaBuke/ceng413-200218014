package main

import (
	"log"
	"math"
	"os"
	"runtime/debug"
	"strconv"
	"strings"
)

const memLimitPercent = 80

var cgroupMemoryFiles = []string{
	"/sys/fs/cgroup/memory.max",
	"/sys/fs/cgroup/memory/memory.limit_in_bytes",
}

func memoryLimit(getenv func(string) string, readFile func(string) ([]byte, error)) (int64, bool) {
	if getenv("GOMEMLIMIT") != "" {
		return 0, false
	}
	for _, path := range cgroupMemoryFiles {
		data, err := readFile(path)
		if err != nil {
			continue
		}
		n, err := strconv.ParseInt(strings.TrimSpace(string(data)), 10, 64)
		if err != nil || n <= 0 || n >= math.MaxInt64/100 {
			return 0, false
		}
		return n / 100 * memLimitPercent, true
	}
	return 0, false
}

func applyMemoryLimit() {
	if limit, ok := memoryLimit(os.Getenv, os.ReadFile); ok {
		debug.SetMemoryLimit(limit)
		log.Printf("memory limit set to %d MiB (%d%% of the container limit)", limit>>20, memLimitPercent)
	}
}
