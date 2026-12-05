package cartridge

import (
	_ "embed"
	"fmt"
)

//go:embed starter.toml
var starterTOML []byte

// Starter parses the embedded starter/demo cartridge.
func Starter() (Cartridge, error) {
	c, err := ParseBytes(starterTOML)
	if err != nil {
		return Cartridge{}, fmt.Errorf("parse embedded starter cartridge: %w", err)
	}
	return c, nil
}
