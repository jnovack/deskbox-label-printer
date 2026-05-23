# deckbox-label-printer

Print 60 × 30 mm deckbox labels on a thermal label printer. Type a card name and
optional subtitle, pick mana colors, and hit **Print** — or drive it from the
command line for batch workflows.

![Sample Label](test/fixtures/test-label.png)

## Features

- Live server-rendered label preview (what you see is exactly what prints)
- Canonical MTG mana color ordering — guilds and shards are arranged correctly
- Beleren Bold typeface throughout, matching the Magic card aesthetic
- Auto-detects thermal label printers via CUPS; no configuration needed for most setups
- One-shot CLI mode for scripted label generation

## Requirements

- macOS or Linux with CUPS installed (`lp`, `lpstat`, `lpoptions` in `$PATH`)
- A thermal label printer configured in CUPS (e.g. DYMO, Brother, Zebra)
- Labels: **60 × 30 mm** (`Custom.60x30mm` CUPS media name)

## Installation

```bash
go install github.com/jnovack/deckbox-label-printer/cmd/deckbox-label-printer@latest
```

Or build from source:

```bash
git clone https://github.com/jnovack/deckbox-label-printer
cd deckbox-label-printer
go build ./cmd/deckbox-label-printer/
```

## Web UI

Start the server and open your browser:

```bash
deckbox-label-printer
# Listening on http://127.0.0.1:8000
```

The interface lets you:

1. Type a **title** (required) and optional **subtitle**
2. Toggle **mana color** buttons (W U B R G C)
3. See an instant preview of the rendered label
4. Click **Print** to send to your printer — the form stays intact so you can print again or adjust

## Command-line (one-shot) mode

Render and print a single label without starting the server:

```bash
# Send directly to printer
deckbox-label-printer --title "Lightning Bolt" --print

# With subtitle and mana colors
deckbox-label-printer --title "Toph, Hardheaded Teacher" \
  --subtitle "This is how I show affection" \
  --mana RG --print

# Write PNG to file instead of printing
deckbox-label-printer --title "Black Lotus" --mana G --png > label.png
```

Mana colors are case-insensitive. Valid values: `W` `U` `B` `R` `G` `C`.
Multi-color combinations are automatically sorted into canonical guild/shard order.

## Flags

| Flag | Env | Default | Description |
| --- | --- | --- | --- |
| `--addr` | `ADDR` | `127.0.0.1:8000` | HTTP listen address (server mode) |
| `--printer` | `PRINTER` | _(auto-detect)_ | Force a specific CUPS printer name |
| `--media` | `MEDIA` | `Custom.60x30mm` | CUPS media size passed to `lp -o media=` |
| `--log-level` | `LOG_LEVEL` | `info` | Log verbosity: `debug` `info` `warn` `error` |
| `--title` | — | — | Label title (one-shot mode) |
| `--subtitle` | — | — | Label subtitle, optional (one-shot mode) |
| `--mana` | — | — | Mana color string, e.g. `WUB` (one-shot mode) |
| `--print` | — | — | One-shot: render and send to printer |
| `--png` | — | — | One-shot: write PNG to stdout |
| `--version` | — | — | Print version and exit |

## Printer auto-detection

When `--printer` is not set, the server scores all CUPS printers and picks the
best match. Thermal and direct-print printers (DYMO, Zebra, Brother 482BT, etc.)
score highest. Pass `--printer <name>` to pin a specific printer. Use
`lpstat -e` to list available printer names.

## Debugging

Run with `--log-level debug` to see the full render pipeline: canvas dimensions,
layout metrics, mana symbol placement, temp file path, and the exact `lp` command
being executed.

```bash
deckbox-label-printer --log-level debug --title "Test" --mana WU --print
```

## Label layout

Title font auto-shrinks to fit the label width. Subtitle is omitted entirely
when left blank. Mana symbols are centered and sized to fit up to five colors
across the label.

## License

MIT
