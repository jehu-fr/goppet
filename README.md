# Goppet - Go PNGTuber

Goppet is a lightweight PNGTuber application written in Go. It uses
[Ebiten](https://ebitengine.org/) for 2D graphics and detects voice with the
microphone to switch between expressions, giving the illusion that the
character is talking.

## Features

- **Microphone reactivity** — while the microphone level exceeds a configurable
  threshold the mouth flaps open/closed so the character looks like they are
  talking. A short `hangover` bridges the gaps between words, and the mouth
  closes again almost immediately after you stop.
- **Auto-blinking** — eyes close periodically at random intervals.
- **Idle animation** — the character gently "floats" up and down.
- **Configuration-driven** — window, audio, blink, idle, images and triggers
  are all described in a single `config.yaml`.
- **Self-contained binary** — the config and images are embedded into the
  executable, so the finished app is a single file you can just run.
- **Extensible** — keyboard triggers and an optional local HTTP trigger API
  (usable from a Stream Deck or a script) sit behind small interfaces.
- **Low resource usage** — one textured quad per frame and a linear scan of the
  audio buffer.

## Requirements

- Go 1.24 or higher.
- To *run* the finished app: Windows.
- No C toolchain is required: the Windows build uses a pure-Go audio backend
  and Ebiten's cgo-free path, so `CGO_ENABLED=0` cross-compilation works from
  Debian/WSL.

## Quick start

```bash
# 1. Build the player and the config tool (Windows binaries by default).
./scripts/build.sh
#   -> dist/goppet.exe
#   -> dist/goppet-config.exe
```

The repository ships with a working `pack/` (config + images), so
`dist/goppet.exe` runs as-is. Double-click it, or:

```bash
./dist/goppet.exe            # on Windows
./dist/goppet.exe -debug     # with an on-screen debug overlay
```

## Configuration

Everything lives in a **pack**: a folder containing `config.yaml` and the
expression images. The pack is embedded into the binary at build time.

```
pack/
  config.yaml
  closedmouth_openeyes.png   # idle
  closedmouth_closedeyes.png # blink
  openmouth_openeyes.png     # talking
  openmouth_closedeyes.png   # talking + blink
```

`config.yaml` (abridged):

```yaml
name: Kass
window: { width: 800, height: 600, background: "#1e1e28", transparent: false, alwaysOnTop: false }
audio:  { threshold: 0.02, attack: 50ms, release: 80ms, flap: 140ms, hangover: 100ms }
blink:  { min: 2s, max: 6s, duration: 160ms }
idle:   { float: { enabled: true, amplitude: 6, speed: 0.5 } }
control: { http: { enabled: false, addr: "127.0.0.1:8787" } }

expressions:
  - { name: idle,       image: closedmouth_openeyes.png,   eyes: open,   mouth: closed }
  - { name: blink,      image: closedmouth_closedeyes.png, eyes: closed, mouth: closed }
  - { name: talk,       image: openmouth_openeyes.png,     eyes: open,   mouth: open   }
  - { name: talk_blink, image: openmouth_closedeyes.png,   eyes: closed, mouth: open   }

triggers:
  - { key: "1", action: expression, target: talk, hold: 500ms }
```

Any field you omit falls back to a sensible default.

### Using an external pack during development

You don't need to rebuild to change the config while iterating:

```bash
go run . -pack ./pack
```

`.gitignore`d paths are not embedded, but a normal `pack/` directory is. The
`-pack` flag overrides the embedded pack at runtime.

## The config tool

`cmd/goppet-config` is a small local web UI (no C dependencies):

```bash
go run ./cmd/goppet-config        # opens http://127.0.0.1:8787
go run ./cmd/goppet-config -no-browser
```

- Drop in your PNGs; expressions are guessed from the filenames.
- Map images to expressions and add extras (e.g. a surprise face).
- Tune threshold, blink and float settings.
- Edit the generated `config.yaml` directly.
- **Export pack (.zip)**, extract it into `pack/`, then run `./scripts/build.sh`.
- Use `-addr 127.0.0.1:PORT` to change the listen address. The default is
  loopback (`127.0.0.1:8787`); avoid binding to a public interface.
- Use `-no-browser` to stop the tool from opening a browser automatically.

## Triggers

Two ways to fire expressions beyond talking/blinking:

1. **Keyboard** — add a `triggers` entry. `hold: 0` keeps the expression while
   the key is held; a positive `hold` shows it for that long.
2. **HTTP API** — set `control.http.enabled: true`, then:

   ```
   GET /expressions
   GET /trigger?name=talk&hold=500ms
   ```

   This is the simplest path to a Stream Deck button or an OBS script.
   The default address is `127.0.0.1:8787`, so the API is only available on
   the local machine unless you change the address.

## Using with OBS

`window.alwaysOnTop` defaults to `false`, so the window can sit behind other
apps and still be captured — you do not need to keep it in front of everything.

- Use OBS **Window Capture** with the **Windows 10 (1903 and up)** method
  (Windows Graphics Capture). The older BitBlt method shows black for
  GPU-accelerated windows. **Game Capture** ("Capture specific window") also
  works.
- The window must not be **minimized** — a minimized window has nothing to
  capture.
- OBS does not preserve transparency, so for streaming keep `transparent: false`
  and set `window.background` to a chroma-key color (e.g. `"#00ff00"`) instead.

## Command-line flags (player)

| Flag      | Description                                        |
|-----------|----------------------------------------------------|
| `-pack`   | Path to a pack directory (overrides the embedded one) |
| `-debug`  | Show FPS / level / expression overlay              |

## Project layout

```
main.go                 Player entry point (embeds pack/)
pack/                   Authored pack: config.yaml + images
cmd/goppet-config/      Config tool (local web UI)
cmd/imgproc/            Optional image downscaler
internal/config/        Config types, defaults, validation
internal/pack/          Loads config.yaml from embedded FS or a directory
internal/audio/         Microphone Source + platform backends
internal/input/         Keyboard triggers -> events
internal/anim/          Idle animations (float)
internal/talk/          Voice-activity detection (threshold + hangover)
internal/avatar/        Expression resolver + renderer
internal/control/       State machine + HTTP trigger API
scripts/build.sh        Cross-compiles both binaries
docs/PLAN.md            Design notes and roadmap
```

## Optional: shrink large images

```bash
go run ./cmd/imgproc -in placeholder -out pack -max 1024
```

## Design notes

See [`docs/PLAN.md`](docs/PLAN.md) for the architecture and roadmap. In short:
inputs (mic, keyboard, HTTP) produce events, a controller maps events to an
expression, and the avatar renders the current expression plus animation
layers. New input sources and animations can be added without touching the
renderer.

## License

MIT
