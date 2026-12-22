//go:build linux

package tool

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestParseProcMemoryStat(t *testing.T) {
	// Fields 3..23 contain state through vsize; field 24 is RSS pages.
	line := "321 (worker name) with ) chars) S 123 321 321 0 -1 4194304 1 2 3 4 5 6 7 8 9 10 11 12 13 4096000 777"
	ppid, rss, ok := parseProcMemoryStat(line)
	if !ok {
		t.Fatal("parseProcMemoryStat rejected valid stat line")
	}
	if ppid != 123 || rss != 777 {
		t.Fatalf("got ppid=%d rss=%d, want ppid=123 rss=777", ppid, rss)
	}
}

func TestMemoryWatchdogHelper(t *testing.T) {
	if os.Getenv("NORMA_TEST_MEMORY_HOG") != "1" {
		return
	}
	var blocks [][]byte
	for {
		block := make([]byte, 8<<20)
		for i := 0; i < len(block); i += os.Getpagesize() {
			block[i] = 1 // fault every page into RSS
		}
		blocks = append(blocks, block)
		runtime.KeepAlive(blocks)
		time.Sleep(20 * time.Millisecond)
	}
}

func TestManagerTerminatesMemoryHeavyProcessTree(t *testing.T) {
	m, err := NewManager(fmt.Sprintf("memory-watchdog-test-%d", os.Getpid()))
	if err != nil {
		t.Fatal(err)
	}
	defer m.Cleanup()
	m.memoryLimitBytes = 48 << 20

	command := fmt.Sprintf("%q -test.run=^TestMemoryWatchdogHelper$", os.Args[0])
	task, err := m.Spawn(SpawnSpec{
		Command: command,
		Env:     []string{"NORMA_TEST_MEMORY_HOG=1"},
	})
	if err != nil {
		t.Fatal(err)
	}
	info, ok := m.Wait(context.Background(), task.ID, 10*time.Second)
	if !ok {
		t.Fatal("memory-heavy helper was not terminated within 10 seconds")
	}
	if info.Status != TaskFailed {
		t.Fatalf("status=%s, want %s", info.Status, TaskFailed)
	}
	output, err := m.Output(task.ID, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output, "process-tree memory") {
		t.Fatalf("missing memory-limit diagnostic in output: %q", output)
	}
}
