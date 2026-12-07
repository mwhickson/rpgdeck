package cartridge

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

// Identity pins a campaign to the cartridge content that produced it.
type Identity struct {
	ID      string `json:"id"`
	Version string `json:"version"`
	Hash    string `json:"hash"`
}

// Identity returns the cartridge's pinned identity. Hash covers the raw TOML
// bytes, so formatting-only edits are treated as content changes.
func (c Cartridge) Identity() Identity {
	return Identity{
		ID:      c.Meta.ID,
		Version: c.Meta.Version,
		Hash:    c.Hash,
	}
}

// IdentityMismatch describes how a stored campaign identity differs from the
// active cartridge. It is returned by CompareIdentity when they do not match.
type IdentityMismatch struct {
	Stored  Identity `json:"stored"`
	Active  Identity `json:"active"`
	Changed []string `json:"changed"`
}

func (m *IdentityMismatch) Error() string {
	if m == nil || len(m.Changed) == 0 {
		return "cartridge identity matches"
	}
	return fmt.Sprintf(
		"cartridge changed (%s): stored %s %s, active %s %s",
		strings.Join(m.Changed, ", "),
		m.Stored.ID, m.Stored.Version,
		m.Active.ID, m.Active.Version,
	)
}

// CompareIdentity returns nil when stored and active match. Otherwise it
// returns a mismatch listing the changed fields. An empty stored identity
// (for example, a legacy campaign) always counts as a mismatch.
func CompareIdentity(stored, active Identity) *IdentityMismatch {
	var changed []string
	if stored.ID != active.ID {
		changed = append(changed, "id")
	}
	if stored.Version != active.Version {
		changed = append(changed, "version")
	}
	if stored.Hash != active.Hash {
		changed = append(changed, "hash")
	}
	if len(changed) == 0 {
		return nil
	}
	return &IdentityMismatch{Stored: stored, Active: active, Changed: changed}
}

func contentHash(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
