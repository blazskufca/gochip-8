package main

import (
	"bytes"
	"testing"
)

func TestNewCHIP8(t *testing.T) {
	t.Parallel()

	rom := []byte{0x60, 0x2A}
	c, err := newCHIP8(rom)
	if err != nil {
		t.Fatalf("newCHIP8() error = %v", err)
	}

	if c.pc != romStartAddress {
		t.Errorf("pc = %#x, want %#x", c.pc, romStartAddress)
	}
	if got := c.memory[romStartAddress : romStartAddress+len(rom)]; !bytes.Equal(got, rom) {
		t.Errorf("ROM bytes = %v, want %v", got, rom)
	}
	if got := c.memory[fontSetStartAddress : fontSetStartAddress+len(fontSet)]; !bytes.Equal(got, fontSet[:]) {
		t.Errorf("font bytes do not match font set")
	}
}

func TestNewCHIP8RejectsOversizedROM(t *testing.T) {
	t.Parallel()

	rom := make([]byte, 4096-romStartAddress+1)
	if _, err := newCHIP8(rom); err == nil {
		t.Fatal("newCHIP8() error = nil, want oversized ROM error")
	}
}

func TestSubtractSetsNoBorrowOnEqualValues(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		opcode uint16
	}{
		{name: "Vx minus Vy", opcode: 0x8125},
		{name: "Vy minus Vx", opcode: 0x8127},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestCHIP8(t, tt.opcode)
			c.registers[1] = 42
			c.registers[2] = 42

			if err := c.step(); err != nil {
				t.Fatalf("step() error = %v", err)
			}
			if c.registers[1] != 0 {
				t.Errorf("V1 = %d, want 0", c.registers[1])
			}
			if c.registers[0xF] != 1 {
				t.Errorf("VF = %d, want 1", c.registers[0xF])
			}
		})
	}
}

func TestDispatchRejectsOpcodeAliases(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		opcode uint16
		setup  func(*chip8)
		check  func(*testing.T, *chip8)
	}{
		{
			name:   "0 family uses low byte",
			opcode: 0x01E0,
			setup:  func(c *chip8) { c.pixelBuffer[0] = true },
			check: func(t *testing.T, c *chip8) {
				if !c.pixelBuffer[0] {
					t.Error("invalid opcode cleared display")
				}
			},
		},
		{
			name:   "5 family requires trailing zero",
			opcode: 0x5121,
			setup:  func(c *chip8) { c.registers[1], c.registers[2] = 7, 7 },
			check:  checkNotSkipped,
		},
		{
			name:   "9 family requires trailing zero",
			opcode: 0x9121,
			setup:  func(c *chip8) { c.registers[1], c.registers[2] = 7, 8 },
			check:  checkNotSkipped,
		},
		{
			name:   "E family uses low byte",
			opcode: 0xE1BE,
			setup: func(c *chip8) {
				c.registers[1] = 2
				c.keypad[2] = true
			},
			check: checkNotSkipped,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestCHIP8(t, tt.opcode)
			tt.setup(c)
			if err := c.step(); err == nil {
				t.Fatal("step() error = nil, want invalid opcode error")
			}
			tt.check(t, c)
		})
	}
}

func TestSoundTimerLastsOneTick(t *testing.T) {
	t.Parallel()

	c, err := newCHIP8([]byte{0x60, 0x01, 0xF0, 0x18})
	if err != nil {
		t.Fatalf("newCHIP8() error = %v", err)
	}
	if err := c.step(); err != nil {
		t.Fatalf("step LD error = %v", err)
	}
	if err := c.step(); err != nil {
		t.Fatalf("step sound timer error = %v", err)
	}
	if !c.soundActive() {
		t.Fatal("soundActive() = false after setting timer to 1")
	}

	c.tickTimers()
	if c.soundActive() {
		t.Fatal("soundActive() = true after timer tick")
	}
}

func TestStepRejectsOutOfBoundsFetch(t *testing.T) {
	t.Parallel()

	c := newTestCHIP8(t, 0)
	c.pc = uint16(len(c.memory) - 1)
	if err := c.step(); err == nil {
		t.Fatal("step() error = nil, want out-of-bounds error")
	}
}

func newTestCHIP8(t *testing.T, opcode uint16) *chip8 {
	t.Helper()
	c, err := newCHIP8([]byte{byte(opcode >> 8), byte(opcode)})
	if err != nil {
		t.Fatalf("newCHIP8() error = %v", err)
	}
	return c
}

func checkNotSkipped(t *testing.T, c *chip8) {
	t.Helper()
	if c.pc != romStartAddress+2 {
		t.Errorf("pc = %#x, want %#x", c.pc, romStartAddress+2)
	}
}
