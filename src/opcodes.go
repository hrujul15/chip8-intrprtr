package main

import "fmt"

// for logical and arithmatic opcodes 8XYN
func decode8XYN(X, Y, N uint8) {

	switch N {
	case 0x0:
		register[X] = register[Y]
	case 0x1:
		register[X] |= register[Y]
	case 0x2:
		register[X] &= register[Y]
	case 0x3:
		register[X] ^= register[Y]
	case 0x4:
		result := uint16(register[X]) + uint16(register[Y])
		if result > 255 {
			register[0xf] = 1
		} else {
			register[0xf] = 0
		}
		register[X] = uint8(result % 256)
	case 0x5:
		result := int16(register[X]) - int16(register[Y])
		if register[X] >= register[Y] {
			register[0xf] = 1
		} else {
			register[0xf] = 0
		}
		register[X] = uint8((result + 256) % 256)
	case 0x6:
		if CHIP_VERSION == 0 {
			register[X] = register[Y]
		}
		register[0xf] = register[X] & 0x1
		register[X] >>= 1
	case 0x7:
		result := int16(register[Y]) - int16(register[X])
		if register[Y] >= register[X] {
			register[0xf] = 1
		} else {
			register[0xf] = 0
		}
		register[X] = uint8((result + 256) % 256)
	case 0xE:
		if CHIP_VERSION == 0 {
			register[X] = register[Y]
		}
		register[0xf] = (register[X] & (1 << 7)) >> 7
		register[X] <<= 1
	}
}
func draw(X uint8, Y uint8, N uint8, g *Game) {
	coordX, coordY := register[X]%64, register[Y]%32
	register[0xf] = 0
	pixelValues := g.pixelValues
	address := Iregister
	fmt.Println("DEBUG: reginfo and height ", register[X], register[Y], N)
	for range N {
		spriteByte := memory[address]
		// fmt.Println("DEBUG: SPRITE BYTE AND ADDRESS: ", spriteByte, address)
		// fmt.Println("DEBUG: COORDS", coordX, coordY)
		for i := 7; i >= 0; i-- {
			// sprite pixel color (only black and white)
			spritePixelColor := (spriteByte >> i) & 0x1
			// black (0,0,0,0), white (255,255,255,255)
			// screen pixel color
			pos := int(4 * (64*int(coordY) + int(coordX)))
			// reached bounds, right edge break way
			fmt.Println("DEBUG: GRID POS", pos)
			if pos >= len(pixelValues) {
				break
			}
			r := pixelValues[pos]
			screenPixelColor := 0
			if r == 255 {
				screenPixelColor = 1
			}
			// if both on, then flip screenpixel to 0 and set flag reg to 1
			if screenPixelColor == 1 && spritePixelColor == 1 {
				register[0xf] = 1
				pixelValues[pos] = 0
				pixelValues[pos+1] = 0
				pixelValues[pos+2] = 0
				pixelValues[pos+3] = 0
			} else if screenPixelColor == 0 && spritePixelColor == 1 {
				pixelValues[pos] = 255
				pixelValues[pos+1] = 255
				pixelValues[pos+2] = 255
				pixelValues[pos+3] = 255
			}
			// fmt.Println("DEBUG: COORDS and pixel col", coordX, coordY, spritePixelColor)
			coordX++
		}
		coordY++
		address++
		coordX = register[X] % 64
	}
}

func clear(g *Game) {
	pixelValues := g.pixelValues
	for i := range pixelValues {
		pixelValues[i] = 0
	}
}
