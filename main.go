package main

import (
	"fmt"
	"math/rand"
	"os"
	"time"
)

const (
	romStartAddress     uint16 = 0x200
	fontsetSize         uint8  = 0x80
	fontsetStartAddress uint8  = 0x50
	videoWidth          uint8  = 64
	videoHeight         uint8  = 32
)

// fontest represents 16 builtin sprites/characetrs which ROMs expect to find
var fontest = [fontsetSize]uint8{
	0xF0, 0x90, 0x90, 0x90, 0xF0, // 0
	0x20, 0x60, 0x20, 0x20, 0x70, // 1
	0xF0, 0x10, 0xF0, 0x80, 0xF0, // 2
	0xF0, 0x10, 0xF0, 0x10, 0xF0, // 3
	0x90, 0x90, 0xF0, 0x10, 0x10, // 4
	0xF0, 0x80, 0xF0, 0x10, 0xF0, // 5
	0xF0, 0x80, 0xF0, 0x90, 0xF0, // 6
	0xF0, 0x10, 0x20, 0x40, 0x40, // 7
	0xF0, 0x90, 0xF0, 0x90, 0xF0, // 8
	0xF0, 0x90, 0xF0, 0x10, 0xF0, // 9
	0xF0, 0x90, 0xF0, 0x90, 0x90, // A
	0xE0, 0x90, 0xE0, 0x90, 0xE0, // B
	0xF0, 0x80, 0x80, 0x80, 0xF0, // C
	0xE0, 0x90, 0x90, 0x90, 0xE0, // D
	0xF0, 0x80, 0xF0, 0x80, 0xF0, // E
	0xF0, 0x80, 0xF0, 0x80, 0x80, // F
}

type CHIP8 struct {
	registers   [16]uint8       // registers represents 16 8-bit CHIP-8 registers labeled V0 to VF
	memory      [4096]uint8     // memory represents CHIP-8 4k of general memory -
	indexReg    uint16          // indexReg is a 16-bit register pointing into memory
	pc          uint16          // pc is a 16-bit registers pointing at the next instruction in instruction stream
	stack       [16]uint16      // stack can store 16 uint16 addresses or values
	sp          uint8           // sp is a 8-bit register pointing at the next value in a stack
	delayTimer  uint8           // delayTimer decrements at 60hz until null
	soundTimer  uint8           // soundTimer decrements at 60hz until null
	keypad      [16]uint8       // keypad stores 16 possible keys CHIP-8 was able to recognize
	pixelBuffer [64 * 32]uint32 // pixelBuffer stores pixels to render on the output device
	opcode      uint16          // opcode is the current decoded opcode
	rng         *rand.Rand      // rng represents an instance of seeded RNG source
}

// NewChip8 creates a new CHIP8 types and returns a pointer to it.
// CHIP8.pc is initialized to romStartAddress (0x200).
// CHIP8.memory is initialized with fontset starting at fontsetStartAddress (0x50).
// CHIP8.rng is initialized with a random source seeded with current time.
func NewChip8() *CHIP8 {
	source := rand.NewSource(time.Now().UnixNano())
	c := &CHIP8{
		pc:  romStartAddress,
		rng: rand.New(source),
	}
	copy(c.memory[fontsetStartAddress:], fontest[:])
	return c
}

// loadROM loads ROM from input file path into CHIP8.memory with the starting address of 0x200.
// If the ROM is too big (0x200 + ROM size > 4096) an error is thrown
func (c *CHIP8) loadROM(filepath string) error {
	file, err := os.ReadFile(filepath)
	if err != nil {
		return err
	}
	maxRomSize := len(c.memory) - int(romStartAddress)
	if len(file) > maxRomSize {
		return fmt.Errorf("ROM file is too large: %d bytes (max %d bytes)", len(file), maxRomSize)
	}
	copy(c.memory[romStartAddress:], file)
	return nil
}

// randByte returns a random uint8 value between 0 and 255
func (c *CHIP8) randByte() uint8 {
	return uint8(c.rng.Intn(256))
}
