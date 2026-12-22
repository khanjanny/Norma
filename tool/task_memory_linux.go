//go:build linux

package tool

import (
	"os"
	"strconv"
	"strings"
)

type procMemoryStat struct {
	ppid     int
	rssBytes int64
}

// processTreeMemoryBytes returns aggregate RSS for rootPID and every descendant.
// A descendant walk is used instead of only the process group because tools such
// as browsers may create their own groups while remaining children of the task.
func processTreeMemoryBytes(rootPID int) (int64, bool) {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return 0, false
	}
	stats := make(map[int]procMemoryStat)
	children := make(map[int][]int)
	pageSize := int64(os.Getpagesize())
	for _, entry := range entries {
		pid, err := strconv.Atoi(entry.Name())
		if err != nil || pid <= 0 {
			continue
		}
		data, err := os.ReadFile("/proc/" + entry.Name() + "/stat")
		if err != nil {
			continue // process exited during the scan
		}
		ppid, rssPages, ok := parseProcMemoryStat(string(data))
		if !ok {
			continue
		}
		stats[pid] = procMemoryStat{ppid: ppid, rssBytes: rssPages * pageSize}
		children[ppid] = append(children[ppid], pid)
	}
	if _, ok := stats[rootPID]; !ok {
		return 0, false
	}

	seen := make(map[int]bool)
	queue := []int{rootPID}
	var total int64
	for len(queue) > 0 {
		pid := queue[0]
		queue = queue[1:]
		if seen[pid] {
			continue
		}
		seen[pid] = true
		if stat, ok := stats[pid]; ok {
			total += stat.rssBytes
		}
		queue = append(queue, children[pid]...)
	}
	return total, true
}

// parseProcMemoryStat extracts ppid (field 4) and RSS pages (field 24) from
// /proc/<pid>/stat. The command name is parenthesized and may contain spaces or
// ')' characters, so fields must be split only after its final closing ')'.
func parseProcMemoryStat(line string) (ppid int, rssPages int64, ok bool) {
	end := strings.LastIndexByte(line, ')')
	if end < 0 || end+1 >= len(line) {
		return 0, 0, false
	}
	fields := strings.Fields(line[end+1:]) // starts at field 3 (state)
	if len(fields) <= 21 {
		return 0, 0, false
	}
	ppid, err := strconv.Atoi(fields[1])
	if err != nil {
		return 0, 0, false
	}
	rssPages, err = strconv.ParseInt(fields[21], 10, 64)
	if err != nil || rssPages < 0 {
		return 0, 0, false
	}
	return ppid, rssPages, true
}
