package main

import (
	"context"
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"log"

	"github.com/mwhickson/rpgdeck/internal/app"
	"github.com/mwhickson/rpgdeck/internal/buildinfo"
	"github.com/mwhickson/rpgdeck/internal/cartridge"
	"github.com/mwhickson/rpgdeck/internal/db"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend
var embeddedFrontend embed.FS

func main() {
	cartridgePath := flag.String("cartridge", "", "path to an external TOML cartridge; defaults to the embedded starter")
	showVersion := flag.Bool("version", false, "print the local build version and exit")
	flag.Parse()

	if *showVersion {
		info := buildinfo.Current()
		fmt.Printf("rpgdeck %s (commit %s, built %s)\n", info.Version, info.Commit, info.BuildDate)
		return
	}

	ctx := context.Background()

	var cart cartridge.Cartridge
	var err error
	if *cartridgePath == "" {
		cart, err = cartridge.Starter()
	} else {
		cart, err = cartridge.LoadFile(*cartridgePath)
	}
	if err != nil {
		log.Fatalf("load cartridge: %v", err)
	}

	conn, err := db.Open(ctx, ":memory:")
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer func() { _ = conn.Close() }()

	assets, err := fs.Sub(embeddedFrontend, "frontend")
	if err != nil {
		log.Fatalf("prepare embedded frontend: %v", err)
	}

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
