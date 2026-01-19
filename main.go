package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"

	mic "goppet/internal/audio"
	"goppet/internal/avatar"
)

const (
	screenWidth  = 800
	screenHeight = 600
)

type Game struct {
	avatar *avatar.Avatar
	mic    *mic.Microphone
}

func (g *Game) Update() error {
	vol := g.mic.GetVolume()
	if err := g.avatar.Update(vol); err != nil {
		return err
	}
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	g.avatar.Draw(screen)
	// Debug info
	msg := fmt.Sprintf("Volume: %.4f", g.mic.GetVolume())
	ebitenutil.DebugPrint(screen, msg)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

type logWriter struct{}

func (writer logWriter) Write(bytes []byte) (int, error) {
	msg := string(bytes)
	if strings.Contains(msg, "XGB:") || strings.Contains(msg, "conn.go:") {
		return len(bytes), nil
	}
	return os.Stderr.Write(bytes)
}

func main() {
	log.SetOutput(new(logWriter))

	// Initialize Audio
	m, err := mic.New()
	if err != nil {
		log.Fatal(err)
	}
	if err := m.Start(); err != nil {
		log.Fatal(err)
	}
	defer m.Stop()

	// Initialize Avatar
	// Assuming images are in "placeholder" folder relative to execution or absolute path
	// Adjust this path if necessary
	placeholderPath := "placeholder"
	a, err := avatar.New(placeholderPath)
	if err != nil {
		log.Fatal(err)
	}

	game := &Game{
		avatar: a,
		mic:    m,
	}

	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Goppet - PNGTuber")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)

	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
