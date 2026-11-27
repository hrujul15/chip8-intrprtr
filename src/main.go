package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

func main() {
	// initialise ebitengine , standard boiler plate
	g := initialise()
	// change to 1 for chip48 or superchip behavior, default is chip8
	CHIP_VERSION = 0
	// Drawing loop
	go func() {
		if err := ebiten.RunGame(g); err != nil {

			log.Fatal(err)
		}
	}()

	// Read file [add cmd line args LATER]
	bin, err := os.ReadFile("../roms/test_opcode.ch8")
	if err != nil {
		log.Fatal(err)
	}
	for i := range bin {
		memory[int(0x200)+i] = bin[i]
	}

	// fetch decode execute loop, running at
	// 700 instructions per second to mimic 70s hardware
	for range time.Tick(time.Second / INSTRUCTION_SPEED) {
		// fmt.Println("DEBUG: PC", PC, "memory", memory[PC])
		instruction := fetch()
		fmt.Printf("PC %d ins %04x\n", PC-2, instruction)
		decodeAndExecute(instruction, g)
		if PC >= uint16(len(memory)) {
			return
		}
	}
}
