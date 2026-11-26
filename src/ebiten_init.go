// initialise game instance for ebitengine, nothing to see
package main

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
)

type Game struct {
	audioContext *audio.Context
	player       *audio.Player
	pixelValues  []byte
}

func (g *Game) Update() error {
	handleTimer(g)
	return nil
}

// here i draw by direct pixel manip by draw opcode command
func (g *Game) Draw(screen *ebiten.Image) {
	screen.WritePixels(g.pixelValues)
	// copy pixel values to a buffer :P
	screen.ReadPixels(g.pixelValues)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return 64, 32
}

func initialise() *Game {
	// load font to memory
	for i := range FONT {
		memory[i] = FONT[i]
	}
	g := Game{}
	g.audioContext = audio.NewContext(SAMPLE_RATE)
	g.player, _ = g.audioContext.NewPlayerF32(&audioStream{})
	g.pixelValues = make([]byte, 4*64*32)
	ebiten.SetWindowSize(64*10, 32*10)
	PC = 0x200
	ebiten.SetWindowTitle("CHIP-8 INTERPERTER")
	return &g
}
