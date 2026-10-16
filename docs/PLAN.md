# Goppet — Improvement Plan

Status: implemented (initial pass)
Last updated: 2026-10-15

## Goal

Turn the hardcoded prototype into a **config-driven, embeddable, extensible**
PNGTuber, while keeping Ebiten. Every hardcoded value in `avatar.go` /
`main.go` becomes a config field, and every input/output becomes an interface
so future triggers (keyboard, Stream Deck, etc.) drop in without touching the
core.

Primary build target: a self-contained **Windows** `.exe` produced from
Debian/WSL, with **no C toolchain required** (`CGO_ENABLED=0`).

## Background: why pure-Go audio

The original prototype used `gen2brain/malgo` (cgo). Cross-compiling cgo code
from Linux to Windows requires MinGW, and Ebiten on Linux also requires cgo.
Ebiten compiles for Windows with `CGO_ENABLED=0`, so the audio backend was the
only remaining cgo dependency.

Decision: implement the **Windows** capture backend in pure Go using the WinMM
`waveIn` API (loaded through `golang.org/x/sys/windows` + `purego` for the
callback). Result: the whole player cross-compiles to Windows with zero C
toolchain. malgo is retained only as an optional non-Windows dev backend behind
a build tag, and a stub keeps all platforms type-checking.

## Package layout

```
goppet/
  main.go                  # player: flags, load pack, wire sources -> controller -> renderer
  pack/                    # authored pack (embedded into the binary)
    config.yaml
    *.png
  cmd/
    goppet-config/         # config tool (local web UI), cross-compiled to .exe
    imgproc/               # existing image resizer, kept as a build step
  internal/
    config/                # types, defaults, load/validate (YAML)
    pack/                  # embed FS or -pack dir; parses config, resolves images
    audio/                 # Source interface + platform backends
    input/                 # keyboard triggers -> events
    anim/                  # Animation behaviors (float, ...), layered
    avatar/                # expression resolver + layered renderer
    control/               # Controller: events -> current expression/state
  scripts/build.sh         # cross-compile both binaries for Windows
```

## Config schema (YAML)

```yaml
name: Kass
window:  { width: 800, height: 600, title: Goppet, resizable: true, transparent: false, alwaysOnTop: false, background: "#1e1e28" }
audio:   { threshold: 0.02, attack: 50ms, release: 80ms, flap: 140ms, hangover: 100ms, device: "" }
blink:   { min: 2s, max: 6s, duration: 160ms }
idle:    { float: { enabled: true, amplitude: 6, speed: 0.5 } }
control: { http: { enabled: false, addr: "127.0.0.1:8787" } }
expressions:
  - { name: idle,       image: closedmouth_openeyes.png,   eyes: open,   mouth: closed }
  - { name: blink,      image: closedmouth_closedeyes.png, eyes: closed, mouth: closed }
  - { name: talk,       image: openmouth_openeyes.png,     eyes: open,   mouth: open   }
  - { name: talk_blink, image: openmouth_closedeyes.png,   eyes: closed, mouth: open   }
triggers:
  - { key: "1", action: expression, target: shock, hold: 500ms }
```

Missing fields fall back to defaults, so a minimal config with just the four
images works.

## Phases

**Phase 0 — Foundations.** `config`, `pack`, `audio.Source`,
`anim.Animation`, `control.Controller`; refactor `avatar` into an expression
resolver + layered renderer.

**Phase 1 — Config-driven runtime.** Window/audio/blink/image settings from
config; mic attack/release smoothing (kills the strobing in the prototype);
idle float animation; debug overlay behind `-debug`.

**Phase 2 — Embedding & build.** `//go:embed pack`; `-pack ./dir` override for
dev/hot-reload; `scripts/build.sh` cross-compiles both binaries for Windows.

**Phase 3 — Config tool.** `cmd/goppet-config`: local web UI (pure Go,
embedded HTML): drag in images, map expressions, tune threshold/blink with a
live browser mic meter, edit the YAML, export a `pack/` zip.

**Phase 4 — Extension points.** Keyboard triggers (`key -> expression`) via
Ebiten input; an optional local HTTP trigger endpoint
(`POST /trigger?name=shock`) which is also the Stream Deck path; animation
layering for one-shots.

## Build

```bash
./scripts/build.sh          # -> dist/goppet.exe, dist/goppet-config.exe
```

No MinGW required: both use `CGO_ENABLED=0 GOOS=windows GOARCH=amd64`.

## Implemented

- `internal/config`: YAML model, defaults, validation, custom `Duration`
  (accepts `"200ms"` or an integer number of milliseconds).
- `internal/pack`: loads `config.yaml` from an embedded FS or a directory.
- `internal/audio`: `Source` interface; pure-Go WinMM `waveIn` backend on
  Windows; malgo behind `!windows && cgo`; a silent stub otherwise.
- `internal/input`: keyboard bindings -> trigger events.
- `internal/anim`: idle float.
- `internal/talk`: voice-activity detection (threshold + hangover).
- `internal/avatar`: loads expression images, resolves by eyes/mouth, renders
  scaled-to-fit + offset.
- `internal/control`: mic attack/release smoothing, mouth flapping while
  talking, random blinking, trigger overrides, and the optional HTTP trigger API.
- `main.go`: `-pack` / `-debug` flags, window setup from config, `go:embed`.
- `cmd/goppet-config`: local web UI that exports a pack zip.
- `scripts/build.sh`, `docs/PLAN.md`, unit tests for config/pack/anim/talk.

## Open items / next steps

- Verify the WinMM capture backend on real Windows hardware.
- Consider a native (non-web) config UI if the browser workflow is undesirable.
- Optional: let the config tool invoke the build (needs the Go toolchain).
- Global (system-wide) hotkeys; per-monitor DPI handling.
