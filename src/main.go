package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

func main() {
	version := flag.Int("ver", 1, "0 for original chip-8 behavior, 1 for chip-48")
	ins_speed := flag.Int("ips", 700, "Set instructions executed per second, default 700")
	rom := flag.String("rom", "", "Enter path to rom file")
	// initialise ebitengine , standard boiler plate
	flag.Parse()
	if *rom == "" {
		fmt.Println("Enter which rom to use!")
		fmt.Println("Usage: ./chip8 -rom=\"path_to_rom\"")
		fmt.Println("Optional parameters can be set by -ips and -ver if some program breaks")
		fmt.Println("ips: Set instructions executed per second, default 700")
		fmt.Println("ver: 0 for original chip-8 behavior, 1 for chip-48")
		return
	}
	g := initialise()
	// change to 0 original chip8 behavior if program breaks, default is chip48
	CHIP_VERSION = uint8(*version)
	INSTRUCTION_SPEED = *ins_speed

	// Drawing loop
	go func() {
		if err := ebiten.RunGame(g); err != nil {

			log.Fatal(err)
		}
	}()

	// Read file [add cmd line args LATER]
	bin, err := os.ReadFile(*rom)
	if err != nil {
		fmt.Println("Enter which rom to use!")
		fmt.Println("Usage: ./chip8 -rom=\"path_to_rom\"")
		fmt.Println("Optional parameters can be set by -ips and -ver if some program breaks")
		fmt.Println("ips: Set instructions executed per second, default 700")
		fmt.Println("ver: 0 for original chip-8 behavior, 1 for chip-48\n")
		log.Fatal(err)
	}
	for i := range bin {
		memory[int(0x200)+i] = bin[i]
	}

	// fetch decode execute loop, running at
	// 700 instructions per second to mimic 70s hardware
	for range time.Tick(time.Second / time.Duration(INSTRUCTION_SPEED)) {
		// fmt.Println("DEBUG: PC", PC, "memory", memory[PC])
		instruction := fetch()
		// fmt.Printf("DEBUG: PC %d ins %04x\n", PC-2, instruction)
		decodeAndExecute(instruction, g)
		if PC >= uint16(len(memory)) {
			return
		}
	}
}
