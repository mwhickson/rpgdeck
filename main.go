package main

import (
	"context"
	"embed"
	"fmt"
	"log"
	"os"

	"github.com/mwhickson/rpgdeck/internal/app"
	"github.com/mwhickson/rpgdeck/internal/cartridge"
	"github.com/mwhickson/rpgdeck/internal/db"
)

//go:embed all:frontend
var assets embed.FS

func main() {
	ctx := context.Background()
	rawCart, err := os.ReadFile("cartridges/starter.toml")
	if err != nil {
		log.Fatalf("load starter cartridge: %v", err)
	}
	cart, err := cartridge.ParseBytes(rawCart)
	if err != nil {
		log.Fatalf("parse starter cartridge: %v", err)
	}

	conn, err := db.Open(ctx, ":memory:")
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer func() { _ = conn.Close() }()

	svc := app.NewService(conn, cart)
	fmt.Printf("rpgdeck core initialized (cartridge=%s, assets=%d files)\n", cart.Meta.ID, countEmbedded(assets))
	_ = svc
}

func countEmbedded(fsys embed.FS) int {
	entries, err := fsys.ReadDir("frontend")
	if err != nil {
		return 0
	}
	return len(entries)
}