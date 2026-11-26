package main

import "fmt"

func display(X uint8, Y uint8, N uint8, g *Game) {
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
