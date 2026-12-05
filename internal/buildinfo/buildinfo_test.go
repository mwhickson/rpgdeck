package buildinfo

import (
	"encoding/json"
	"testing"
)

func TestCurrentReportsPackageMetadata(t *testing.T) {
	info := Current()

	if info.Version != Version {
		t.Errorf("Version = %q, want %q", info.Version, Version)
	}
	if info.Commit != Commit {
		t.Errorf("Commit = %q, want %q", info.Commit, Commit)
	}
	if info.BuildDate != BuildDate {
		t.Errorf("BuildDate = %q, want %q", info.BuildDate, BuildDate)
	}

	if _, err := json.Marshal(info); err != nil {
		t.Errorf("Info is not JSON serializable: %v", err)
	}
}
