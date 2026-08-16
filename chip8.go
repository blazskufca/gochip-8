package main

import (
	"fmt"
	"math/rand"
	"time"
)

const (
	romStartAddress     = 0x200
	fontSetStartAddress = 0x50
	videoWidth          = 64
	videoHeight         = 32
)

var fontSet = [...]uint8{
	0xF0, 0x90, 0x90, 0x90, 0xF0,
	0x20, 0x60, 0x20, 0x20, 0x70,
	0xF0, 0x10, 0xF0, 0x80, 0xF0,
	0xF0, 0x10, 0xF0, 0x10, 0xF0,
	0x90, 0x90, 0xF0, 0x10, 0x10,
	0xF0, 0x80, 0xF0, 0x10, 0xF0,
	0xF0, 0x80, 0xF0, 0x90, 0xF0,
	0xF0, 0x10, 0x20, 0x40, 0x40,
	0xF0, 0x90, 0xF0, 0x90, 0xF0,
	0xF0, 0x90, 0xF0, 0x10, 0xF0,
	0xF0, 0x90, 0xF0, 0x90, 0x90,
	0xE0, 0x90, 0xE0, 0x90, 0xE0,
	0xF0, 0x80, 0x80, 0x80, 0xF0,
	0xE0, 0x90, 0x90, 0x90, 0xE0,
	0xF0, 0x80, 0xF0, 0x80, 0xF0,
	0xF0, 0x80, 0xF0, 0x80, 0x80,
}

type chip8 struct {
	registers   [16]uint8
	memory      [4096]uint8
	indexReg    uint16
	pc          uint16
	stack       [16]uint16
	sp          uint8
	delayTimer  uint8
	soundTimer  uint8
	keypad      [16]bool
	pixelBuffer [videoWidth * videoHeight]bool
	opcode      uint16
	stepErr     error
	rng         *rand.Rand
	table       [0x10]opFn
	table0      [0x100]opFn
	table8      [0x10]opFn
	tableE      [0x100]opFn
	tableF      [0x100]opFn
}

func newCHIP8(rom []byte) (*chip8, error) {
	c := &chip8{
		pc:  romStartAddress,
		rng: rand.New(rand.NewSource(time.Now().UnixNano())),
	}
	copy(c.memory[fontSetStartAddress:], fontSet[:])
	if err := c.loadROM(rom); err != nil {
		return nil, err
	}
	c.initTables()
	return c, nil
}

func (c *chip8) loadROM(rom []byte) error {
	maxSize := len(c.memory) - romStartAddress
	if len(rom) > maxSize {
		return fmt.Errorf("ROM is too large: %d bytes (max %d)", len(rom), maxSize)
	}
	copy(c.memory[romStartAddress:], rom)
	return nil
}

func (c *chip8) step() error {
	if int(c.pc)+1 >= len(c.memory) {
		return fmt.Errorf("instruction at %#04x exceeds memory", c.pc)
	}

	c.opcode = uint16(c.memory[c.pc])<<8 | uint16(c.memory[c.pc+1])
	c.pc += 2
	c.stepErr = nil
	c.table[c.opcode>>12]()
	return c.stepErr
}

func (c *chip8) tickTimers() {
	if c.delayTimer > 0 {
		c.delayTimer--
	}
	if c.soundTimer > 0 {
		c.soundTimer--
	}
}

func (c *chip8) setKey(key uint8, pressed bool) {
	c.keypad[key] = pressed
}

func (c *chip8) clearKeys() {
	clear(c.keypad[:])
}

func (c *chip8) display() []bool {
	return c.pixelBuffer[:]
}

func (c *chip8) soundActive() bool {
	return c.soundTimer > 0
}

func (c *chip8) randByte() uint8 {
	return uint8(c.rng.Intn(256))
}
