package main

import (
	"math"
	"time"
)



type audioStream struct {
	pos int64
}


// picked up straight from ebiten audio example, no change
func (s *audioStream) Read(buf []byte) (int, error) {
	const bytesPerSample = 8

	n := len(buf) / bytesPerSample * bytesPerSample

	const length = SAMPLE_RATE / BEEP_FREQUENCY
	for i := 0; i < n/bytesPerSample; i++ {
		v := math.Float32bits(float32(math.Sin(2 * math.Pi * float64(s.pos/bytesPerSample+int64(i)) / length)))
		buf[8*i] = byte(v)
		buf[8*i+1] = byte(v >> 8)
		buf[8*i+2] = byte(v >> 16)
		buf[8*i+3] = byte(v >> 24)
		buf[8*i+4] = byte(v)
		buf[8*i+5] = byte(v >> 8)
		buf[8*i+6] = byte(v >> 16)
		buf[8*i+7] = byte(v >> 24)
	}

	s.pos += int64(n)
	s.pos %= length * bytesPerSample
	// fmt.Println("CALLED")
	return n, nil
}

// Close is io.Closer's Close.
func (s *audioStream) Close() error {
	return nil
}

func decrementSoundTimer(g *Game) {
	go func() {
		for range time.Tick(time.Second / 60) {
			soundTimer -= 1.0
			if soundTimer <= 0 {
				g.player.Pause()
				break
			}
		}
	}()

	g.player.Play()
}

func handleTimer(g *Game) {
	if soundTimer > 0 {
		g.player.Play()
		soundTimer--
	} else {
		g.player.Pause()
	}
	if delayTimer > 0 {
		delayTimer--
	}
}
