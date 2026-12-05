package main

import (
	"context"
	"embed"
	"log"
	"os"

	"github.com/mwhickson/rpgdeck/internal/app"
	"github.com/mwhickson/rpgdeck/internal/cartridge"
	"github.com/mwhickson/rpgdeck/internal/db"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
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

	err = wails.Run(&options.App{
		Title:  "rpgdeck",
		Width:  1280,
		Height: 800,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		Bind: []interface{}{
			svc,
		},
	})
	if err != nil {
		log.Fatalf("wails run: %v", err)
	}
}