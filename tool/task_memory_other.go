//go:build !linux

package tool

// processTreeMemoryBytes reports unavailable on platforms without /proc RSS
// accounting. The task output and timeout guards remain active there.
func processTreeMemoryBytes(_ int) (int64, bool) { return 0, false }
