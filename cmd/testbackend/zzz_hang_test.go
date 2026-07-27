package main

import (
	"testing"
	"time"
)

// Throwaway test for T013 (FR-008 timeout validation) — deliberately hangs longer than
// the temporarily-lowered CI job timeout. Removed immediately after the validation run.
func TestZZZDeliberateHangForTimeoutValidation(t *testing.T) {
	time.Sleep(3 * time.Minute)
}
