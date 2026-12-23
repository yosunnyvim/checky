package main

import (
	"os"
	"strconv"
	"strings"
)

func getMem(lines []string) ([]int64, error) {
	totalFields := strings.Fields(lines[0])
	availableFields := strings.Fields(lines[2])

	total, err := strconv.ParseInt(totalFields[1], 10, 64)
	if err != nil {
		return nil, err
	}
	available, err := strconv.ParseInt(availableFields[1], 10, 64)
	if err != nil {
		return nil, err
	}
	used := total - available
	return []int64{available, used}, nil
}

func memInfo() ([]int64, error) {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return nil, err
	}
	lines := strings.Split(string(data), "\n")
	return getMem(lines)
}
