# Goppet - Go PNGTuber

Goppet is a lightweight PNGTuber software written in Go. It uses [Ebiten](https://ebitengine.org/) for 2D graphics and [Malgo](https://github.com/gen2brain/malgo) for microphone input processing.

## Features
- **Microphone Reactivity**: Character mouth opens when the microphone volume exceeds a threshold.
- **Auto-Blinking**: Character eyes blink periodically at random intervals.
- **Low Resource Usage**: Designed to run efficiently alongside heavy games/applications.

## Requirements
- Go 1.21 or higher
- GCC (for cgo, required by Malgo)
- WSL2 (Ubuntu) or Windows

## Setup & Installation

1. **Install Dependencies**
   Since this project uses CGO (for audio), ensure you have `gcc` installed (`sudo apt install build-essential` on Ubuntu/WSL).
   
   Run the following to download Go modules:
   ```bash
   go mod tidy
   ```
   *Note: If `go mod tidy` fails, try manually installing the packages:*
   ```bash
   go get github.com/hajimehoshi/ebiten/v2
   go get github.com/gen2brain/malgo
   ```

2. **Assets**
   Place your images in the `placeholder` folder (or configure the path in `main.go`).
   The software looks for specific image naming conventions or the default file names provided in the source code (`internal/avatar/avatar.go`).

   **Default states:**
   - Open Eyes, Closed Mouth (Idle)
   - Closed Eyes, Closed Mouth (Blink)
   - Open Eyes, Open Mouth (Ref talking)
   - Closed Eyes, Open Mouth (Talking + Blink)

3. **Running the App**
   ```bash
   go run .
   ```

## Configuration
- **Microphone Sensitivity**: Adjust `threshold` in `internal/avatar/avatar.go`.
- **Blink Rate**: Adjust `blinkInterval` in `internal/avatar/avatar.go`.

## License
MIT
