package main

import (
	"context"
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"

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
	dataDir := flag.String("data", "", "data directory for the campaign database; defaults to the user config directory")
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

	dir := *dataDir
	if dir == "" {
		dir, err = defaultDataDir()
		if err != nil {
			log.Fatalf("resolve user config directory: %v", err)
		}
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		log.Fatalf("create data directory %q: %v", dir, err)
	}
	dbPath := filepath.Join(dir, "rpgdeck.sqlite")
	log.Printf("rpgdeck data directory: %s", dir)

	conn, err := db.Open(ctx, dbPath)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer func() { _ = conn.Close() }()

	assets, err := fs.Sub(embeddedFrontend, "frontend")
	if err != nil {
		log.Fatalf("prepare embedded frontend: %v", err)
	}

	svc := app.NewService(conn, cart)
	svc.SetExportDir(filepath.Join(dir, "exports"))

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

// defaultDataDir returns the per-user directory for the campaign database.
func defaultDataDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "rpgdeck"), nil
}
