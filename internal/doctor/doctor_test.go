package doctor

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunHasPlatformAndChecks(t *testing.T) {
	r := Run()
	if r.Version == "" || r.GOOS == "" || r.Architecture == "" {
		t.Fatal("missing platform metadata")
	}
	if len(r.Checks) == 0 {
		t.Fatal("expected command checks")
	}
}

func TestPrintIncludesSafetyNotes(t *testing.T) {
	var b bytes.Buffer
	Print(&b, Report{
		Version:      "test",
		GOOS:         "android",
		Architecture: "arm64",
		Notes:        []string{"read-only"},
	})
	if !strings.Contains(b.String(), "read-only") {
		t.Fatal("missing safety note")
	}
}
