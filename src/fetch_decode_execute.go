package main

import "fmt"



func fetch() (instruction uint16) {

	if PC < uint16(len(memory)) {
		// fmt.Printf("DEBUG: ins %x, mem %x\n", instruction, memory[PC])
		instruction |= uint16(uint16(memory[PC]) << 8)
		PC++
	}
	// fmt.Printf("DEBUG: ins %x\n", instruction)
	if PC < uint16(len(memory)) {
		// fmt.Printf("DEBUG: ins %x, mem %x\n", instruction, uint16(uint16(memory[PC])<<8))
		instruction |= uint16(memory[PC])
		PC++
	}
	// fmt.Printf("DEBUG: ins %x\n", instruction)
	return
}

func decodeAndExecute(instruction uint16, g *Game) {

	// Decode
	nibble := [4]uint8{}
	for i := range nibble {
		// fmt.Printf("DEBUG %04x, normal %04x\n", (uint16(0xF) << (i * 4)), 0xf)
		nibble[3-i] = uint8(((instruction) & (uint16(0xF) << (i * 4))) >> (i * 4))
		fmt.Printf("DEBUG: nibble no. %d, nibble content %04x\n", 3-i, nibble[3-i])
	}
	// Get nibble info according to standard nibble naming convention
	X := nibble[1]
	Y := nibble[2]
	N := nibble[3]
	NN := uint8((uint16(nibble[2]) << 4) | uint16(nibble[3]))
	NNN := uint16(uint16(nibble[1])<<8) | (uint16(NN))
	fmt.Printf("DEBUG: NN %04x, NNN %04x\n", NN, NNN)


	// Execute
	// complex instructions abstracted to their own function
	switch nibble[0] {
	case 0x0:
		fmt.Println(("DEBUG: clear"))
		clear(g)
	case 0x1:
		fmt.Printf("DEBUG: jump to %d\n", NNN)
		PC = uint16(NNN)	
	case 0x6:
		fmt.Printf("DEBUG: set reg %d value %d\n", X, NN)
		register[X] = NN
	case 0x7:
		fmt.Printf("DEBUG: add to reg %d value %d\n", X, NN)
		register[X] += NN
	case 0xA:
		fmt.Printf("DEBUG: set index reg %d\n", NNN)
		Iregister = NNN
	case 0xD:
		fmt.Printf("DEBUG: draw pixel\n")
		display(X, Y, N, g)
	}
}
