package main

import (
	"math"
)

const (
	sampleRate    = 48000
	beepFrequency = 440
	beepVolume    = 0.15
	bytesPerFrame = 2 * 4
)

type squareWave struct {
	high, low                [4]byte
	periodFrames, halfPeriod int64
	pos                      int64
}

func newSquareWave() *squareWave {
	s := &squareWave{
		periodFrames: sampleRate / beepFrequency,
	}
	s.halfPeriod = s.periodFrames / 2

	// math.Float32bits gives us the IEEE 754 representation; ebiten wants it
	// little endian, so the low order byte goes first.
	for i, v := range []float32{beepVolume, -beepVolume} {
		bits := math.Float32bits(v)
		dst := &s.high
		if i == 1 {
			dst = &s.low
		}
		dst[0] = byte(bits)
		dst[1] = byte(bits >> 8)
		dst[2] = byte(bits >> 16)
		dst[3] = byte(bits >> 24)
	}

	return s
}

func (s *squareWave) Read(buf []byte) (int, error) {
	for i := range buf {
		pos := s.pos + int64(i)

		frame := pos / bytesPerFrame
		sample := &s.high
		if frame%s.periodFrames >= s.halfPeriod {
			sample = &s.low
		}
		buf[i] = sample[pos%4]
	}

	s.pos = (s.pos + int64(len(buf))) % (s.periodFrames * bytesPerFrame)

	return len(buf), nil
}
