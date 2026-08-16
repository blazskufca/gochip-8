package main

import "fmt"

func (c *chip8) op00E0() {
	clear(c.pixelBuffer[:])
}

func (c *chip8) op00EE() {
	c.sp--
	c.pc = c.stack[c.sp]
}

func (c *chip8) op1nnn() {
	address := c.opcode & 0x0FFF
	c.pc = address
}

func (c *chip8) op2nnn() {
	address := c.opcode & 0x0FFF
	c.stack[c.sp] = c.pc
	c.sp++
	c.pc = address
}

func (c *chip8) op3xkk() {
	vx := (c.opcode & 0x0F00) >> 8
	value := uint8(c.opcode)
	if c.registers[vx] == value {
		c.pc += 2
	}
}

func (c *chip8) op4xkk() {
	vx := (c.opcode & 0x0F00) >> 8
	value := uint8(c.opcode)
	if c.registers[vx] != value {
		c.pc += 2
	}
}

func (c *chip8) op5xy0() {
	vx := (c.opcode & 0x0F00) >> 8
	vy := (c.opcode & 0x00F0) >> 4
	if c.registers[vx] == c.registers[vy] {
		c.pc += 2
	}
}

func (c *chip8) op6xkk() {
	vx := (c.opcode & 0x0F00) >> 8
	c.registers[vx] = uint8(c.opcode)
}

func (c *chip8) op7xkk() {
	vx := (c.opcode & 0x0F00) >> 8
	c.registers[vx] += uint8(c.opcode)
}

func (c *chip8) op8xy0() {
	vx := (c.opcode & 0x0F00) >> 8
	vy := (c.opcode & 0x00F0) >> 4
	c.registers[vx] = c.registers[vy]
}

func (c *chip8) op8xy1() {
	vx := (c.opcode & 0x0F00) >> 8
	vy := (c.opcode & 0x00F0) >> 4
	c.registers[vx] |= c.registers[vy]
}

func (c *chip8) op8xy2() {
	vx := (c.opcode & 0x0F00) >> 8
	vy := (c.opcode & 0x00F0) >> 4
	c.registers[vx] &= c.registers[vy]
}

func (c *chip8) op8xy3() {
	vx := (c.opcode & 0x0F00) >> 8
	vy := (c.opcode & 0x00F0) >> 4
	c.registers[vx] ^= c.registers[vy]
}

func (c *chip8) op8xy4() {
	vx := (c.opcode & 0x0F00) >> 8
	vy := (c.opcode & 0x00F0) >> 4
	sum := uint16(c.registers[vx]) + uint16(c.registers[vy])
	var carry uint8
	if sum > 255 {
		carry = 1
	}
	c.registers[vx] = uint8(sum)
	c.registers[0xF] = carry
}

func (c *chip8) op8xy5() {
	vx := (c.opcode & 0x0F00) >> 8
	vy := (c.opcode & 0x00F0) >> 4
	var noBorrow uint8
	if c.registers[vx] >= c.registers[vy] {
		noBorrow = 1
	}
	c.registers[vx] -= c.registers[vy]
	c.registers[0xF] = noBorrow
}

func (c *chip8) op8xy6() {
	vx := (c.opcode & 0x0F00) >> 8
	lsb := c.registers[vx] & 0x1
	c.registers[vx] >>= 1
	c.registers[0xF] = lsb
}

func (c *chip8) op8xy7() {
	vx := (c.opcode & 0x0F00) >> 8
	vy := (c.opcode & 0x00F0) >> 4
	var noBorrow uint8
	if c.registers[vy] >= c.registers[vx] {
		noBorrow = 1
	}
	c.registers[vx] = c.registers[vy] - c.registers[vx]
	c.registers[0xF] = noBorrow
}

func (c *chip8) op8xyE() {
	vx := (c.opcode & 0x0F00) >> 8
	msb := (c.registers[vx] & 0x80) >> 7
	c.registers[vx] <<= 1
	c.registers[0xF] = msb
}

func (c *chip8) op9xy0() {
	vx := (c.opcode & 0x0F00) >> 8
	vy := (c.opcode & 0x00F0) >> 4
	if c.registers[vx] != c.registers[vy] {
		c.pc += 2
	}
}

func (c *chip8) opANNN() {
	address := c.opcode & 0x0FFF
	c.indexReg = address
}

func (c *chip8) opBNNN() {
	address := c.opcode & 0x0FFF
	c.pc = address + uint16(c.registers[0])
}

func (c *chip8) opCxkk() {
	vx := (c.opcode & 0x0F00) >> 8
	c.registers[vx] = c.randByte() & uint8(c.opcode)
}

func (c *chip8) opDxyn() {
	vx := (c.opcode & 0x0F00) >> 8
	vy := (c.opcode & 0x00F0) >> 4
	height := c.opcode & 0x000F

	xpos := uint16(c.registers[vx] % videoWidth)
	ypos := uint16(c.registers[vy] % videoHeight)

	c.registers[0xF] = 0

	for row := uint16(0); row < height; row++ {
		spriteByte := c.memory[c.indexReg+row]

		for col := uint16(0); col < 8; col++ {
			spritePixel := spriteByte & (0x80 >> col)

			pixelX := xpos + col
			pixelY := ypos + row

			// This interpreter clips sprites at the display edge rather than wrapping.
			if pixelX >= uint16(videoWidth) || pixelY >= uint16(videoHeight) {
				continue
			}

			bufferIndex := (pixelY * uint16(videoWidth)) + pixelX

			if spritePixel != 0 {
				if c.pixelBuffer[bufferIndex] {
					c.registers[0xF] = 1
				}
				c.pixelBuffer[bufferIndex] = !c.pixelBuffer[bufferIndex]
			}
		}
	}
}

func (c *chip8) opEx9E() {
	vx := (c.opcode & 0x0F00) >> 8
	key := c.registers[vx] & 0x0F
	if c.keypad[key] {
		c.pc += 2
	}
}

func (c *chip8) opExA1() {
	vx := (c.opcode & 0x0F00) >> 8
	key := c.registers[vx] & 0x0F
	if !c.keypad[key] {
		c.pc += 2
	}
}

func (c *chip8) opFx07() {
	vx := (c.opcode & 0x0F00) >> 8
	c.registers[vx] = c.delayTimer
}

func (c *chip8) opFx0A() {
	vx := (c.opcode & 0x0F00) >> 8

	for i := uint8(0); i < 16; i++ {
		if c.keypad[i] {
			c.registers[vx] = i
			return
		}
	}

	// Retry this instruction until a key is pressed.
	c.pc -= 2
}

func (c *chip8) opFx15() {
	vx := (c.opcode & 0x0F00) >> 8
	c.delayTimer = c.registers[vx]
}

func (c *chip8) opFx18() {
	vx := (c.opcode & 0x0F00) >> 8
	c.soundTimer = c.registers[vx]
}

func (c *chip8) opFx1E() {
	vx := (c.opcode & 0x0F00) >> 8
	c.indexReg += uint16(c.registers[vx])
}

func (c *chip8) opFx29() {
	vx := (c.opcode & 0x0F00) >> 8
	digit := c.registers[vx] & 0x0F

	c.indexReg = fontSetStartAddress + (5 * uint16(digit))
}

func (c *chip8) opFx33() {
	vx := c.registers[(c.opcode&0x0F00)>>8]
	c.memory[c.indexReg+2] = vx % 10
	vx /= 10
	c.memory[c.indexReg+1] = vx % 10
	vx /= 10
	c.memory[c.indexReg] = vx % 10
}

func (c *chip8) opFx55() {
	vx := (c.opcode & 0x0F00) >> 8
	for i := uint16(0); i <= vx; i++ {
		c.memory[c.indexReg+i] = c.registers[i]
	}
}

func (c *chip8) opFx65() {
	vx := (c.opcode & 0x0F00) >> 8
	for i := uint16(0); i <= vx; i++ {
		c.registers[i] = c.memory[c.indexReg+i]
	}
}

func (c *chip8) opNull() {
	c.stepErr = fmt.Errorf("invalid opcode %04X at %04X", c.opcode, c.pc-2)
}
