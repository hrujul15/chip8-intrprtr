package main

import (
	"math/rand"
)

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
		// fmt.Printf("DEBUG: nibble no. %d, nibble content %04x\n", 3-i, nibble[3-i])
	}
	// Get nibble info according to standard nibble naming convention
	X := nibble[1]
	Y := nibble[2]
	N := nibble[3]
	NN := uint8((uint16(nibble[2]) << 4) | uint16(nibble[3]))
	NNN := uint16(uint16(nibble[1])<<8) | (uint16(NN))
	// fmt.Printf("DEBUG: NN %04x, NNN %04x\n", NN, NNN)

	// Execute
	// complex instructions abstracted to their own function
	// 0nnn SKIPPED
	switch nibble[0] {
	case 0x0:
		switch nibble[3] {
		case 0x0:
			// 00E0
			// fmt.Println("DEBUG: clear")
			clear(g)
		case 0xE:
			// 00EE
			// ONLY CALL THIS WHEN RETURNING FROM SOME OTHER SUBROUTINE
			PC = stack[len(stack)-1]
			// fmt.Println("DEBUG: returning to PC ", PC)
			stack = stack[:len(stack)-1]
		}
	case 0x1:
		// 1NNN
		// fmt.Printf("DEBUG: jump to %d\n", NNN)
		PC = uint16(NNN)
	case 0x2:
		// 2NNN
		// fmt.Printf("DEBUG: put %d to stack, going to %d\n", PC, NNN)
		stack = append(stack, PC)
		PC = NNN
	case 0x3:
		// 3XNN
		// fmt.Printf("DEBUG: (equal)Skipping? ")
		if register[X] == NN {
			PC += 2
			// fmt.Printf("YES\n")
		}
	case 0x4:
		// 4XNN
		// fmt.Printf("DEBUG: (not equal)Skipping? ")
		if register[X] != NN {
			PC += 2
			// fmt.Printf("YES\n")
		}
	case 0x5:
		// 5XY0
		// fmt.Printf("DEBUG: is reg[X] == reg[Y]? ")
		if register[X] == register[Y] {
			PC += 2
			// fmt.Printf("YES\n")
		}
	case 0x6:
		// fmt.Printf("DEBUG: set reg %d value %d\n", X, NN)
		register[X] = NN
	case 0x7:
		// fmt.Printf("DEBUG: add to reg %d value %d\n", X, NN)
		register[X] += NN
	// LOGICAL INSTRUCTIONS
	case 0x8:
		// 8XYN
		// fmt.Printf("DEBUG: Logical operations")
		decode8XYN(X, Y, N)
	case 0x9:
		// 9XY0
		// fmt.Printf("DEBUG: is reg[X] != reg[Y]? ")
		if register[X] != register[Y] {
			PC += 2
			// fmt.Printf("YES\n")
		}
	case 0xA:
		// fmt.Printf("DEBUG: set index reg %d\n", NNN)
		Iregister = NNN

	case 0xB: // !!! AMBIGUOUS INSTRUCTION !!!
		if CHIP_VERSION == 0 {
			// fmt.Printf("DEBUG: jump to %d with offset %d\n", NNN, register[0])
			PC = uint16(NNN + uint16(register[0]))
		} else {
			// chip48 modified this unintentionally :P
			// fmt.Printf("DEBUG: jump to %d with offset %d\n", NNN, register[X])
			PC = uint16(NNN + uint16(register[X]))
		}
	case 0xC:
		// CXNN
		num := rand.Int31()
		register[X] = uint8(num & int32(NN))
	case 0xD:
		// fmt.Printf("DEBUG: draw pixel\n")
		DXYN(X, Y, N, g)
	// case 0xE:
	case 0xE:
		// fmt.Printf("DEBUG: Skip if key pressed\n")
		decodeEXNN(X, NN)
	case 0xF:
		decodeFXNN(X, NN)
	}
}
