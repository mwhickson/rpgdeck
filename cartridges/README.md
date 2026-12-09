# Cartridges

rpgdeck ships with an embedded starter/demo cartridge so the app runs out of the box. It is compiled into the binary from `internal/cartridge/starter.toml`.

Put custom cartridges here and point the app at one:

```bash
go run -tags 'production webkit2_41' ./cmd/rpgdeck -cartridge cartridges/my-frontier.toml
```

Copy `internal/cartridge/starter.toml` as a starting point. The embedded cartridge is demo content, not canon.

Table entries accept an optional map colour, applied to revealed hexes:

```toml
[[tables.terrain.entries]]
weight = 30
value = "Open Plains"
color = "#33503a"
```

Colours must be `#rgb` or `#rrggbb`; invalid values fail cartridge loading.
