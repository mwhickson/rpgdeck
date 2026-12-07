package cartridge

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const identityFixture = `[meta]
id = "fixture-frontier"
name = "Fixture Frontier"
version = "1.2.3"
system = "fixture"

[[tables.terrain.entries]]
value = "Open Plains"
weight = 1
`

func TestParseBytesComputesStableContentHash(t *testing.T) {
	data := []byte(identityFixture)
	c, err := ParseBytes(data)
	if err != nil {
		t.Fatalf("ParseBytes: %v", err)
	}

	sum := sha256.Sum256(data)
	want := hex.EncodeToString(sum[:])
	if c.Hash != want {
		t.Fatalf("Hash = %q, want %q", c.Hash, want)
	}

	again, err := ParseBytes(data)
	if err != nil {
		t.Fatalf("ParseBytes again: %v", err)
	}
	if again.Hash != c.Hash {
		t.Fatalf("hash is not stable: first %q, second %q", c.Hash, again.Hash)
	}

	changed := []byte(strings.Replace(string(data), "1.2.3", "1.2.4", 1))
	updated, err := ParseBytes(changed)
	if err != nil {
		t.Fatalf("ParseBytes changed: %v", err)
	}
	if updated.Hash == c.Hash {
		t.Fatal("hash did not change when content changed")
	}
	if updated.Identity().Version != "1.2.4" {
		t.Fatalf("changed identity version = %q, want 1.2.4", updated.Identity().Version)
	}
}

func TestParseBytesHashesRawBytesIncludingFormatting(t *testing.T) {
	base, err := ParseBytes([]byte(identityFixture))
	if err != nil {
		t.Fatalf("ParseBytes base: %v", err)
	}
	// Semantic content is identical; only whitespace differs.
	reformatted := []byte(strings.Replace(identityFixture, "\n", "\n\n", 1))
	got, err := ParseBytes(reformatted)
	if err != nil {
		t.Fatalf("ParseBytes reformatted: %v", err)
	}
	if got.Hash == base.Hash {
		t.Fatal("formatting-only edit did not change the content hash")
	}
}

func TestLoadFileHashesRawFileBytes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "fixture.toml")
	if err := os.WriteFile(path, []byte(identityFixture), 0o600); err != nil {
		t.Fatalf("write fixture: %v", err)
	}

	c, err := LoadFile(path)
	if err != nil {
		t.Fatalf("LoadFile: %v", err)
	}
	sum := sha256.Sum256([]byte(identityFixture))
	if want := hex.EncodeToString(sum[:]); c.Hash != want {
		t.Fatalf("LoadFile hash = %q, want %q", c.Hash, want)
	}
}

func TestStarterHasIdentityHash(t *testing.T) {
	c, err := Starter()
	if err != nil {
		t.Fatalf("Starter: %v", err)
	}
	id := c.Identity()
	if id.ID == "" || id.Version == "" {
		t.Fatalf("starter identity incomplete: %+v", id)
	}
	if len(id.Hash) != sha256.Size*2 {
		t.Fatalf("starter hash length = %d, want %d hex chars", len(id.Hash), sha256.Size*2)
	}
}

func TestCompareIdentity(t *testing.T) {
	active := Identity{ID: "fixture-frontier", Version: "1.2.3", Hash: "aaa"}

	tests := []struct {
		name       string
		stored     Identity
		wantChange []string
	}{
		{
			name:   "matching",
			stored: active,
		},
		{
			name:       "changed id",
			stored:     Identity{ID: "other", Version: active.Version, Hash: active.Hash},
			wantChange: []string{"id"},
		},
		{
			name:       "changed version",
			stored:     Identity{ID: active.ID, Version: "1.0.0", Hash: active.Hash},
			wantChange: []string{"version"},
		},
		{
			name:       "changed hash",
			stored:     Identity{ID: active.ID, Version: active.Version, Hash: "bbb"},
			wantChange: []string{"hash"},
		},
		{
			name:       "legacy empty identity",
			stored:     Identity{},
			wantChange: []string{"id", "version", "hash"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mismatch := CompareIdentity(tt.stored, active)
			if len(tt.wantChange) == 0 {
				if mismatch != nil {
					t.Fatalf("CompareIdentity = %+v, want nil", mismatch)
				}
				return
			}
			if mismatch == nil {
				t.Fatal("CompareIdentity returned nil, want a mismatch")
			}
			if strings.Join(mismatch.Changed, ",") != strings.Join(tt.wantChange, ",") {
				t.Errorf("changed fields = %v, want %v", mismatch.Changed, tt.wantChange)
			}
			if mismatch.Error() == "" {
				t.Error("mismatch Error() is empty")
			}
		})
	}
}
