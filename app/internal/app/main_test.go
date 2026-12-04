package app

import (
	"os"
	"testing"
	"time"
)

// Every vault a test opens gets a due-date scanner. Left to itself it
// would scan a few seconds in, and a slow test with a card due would
// find a notification on its feed that it never asked for. Tests scan
// when they mean to (vault.due.Scan).
func TestMain(m *testing.M) {
	dueFirstScan = time.Hour
	os.Exit(m.Run())
}
