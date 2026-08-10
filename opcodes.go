package main

// op00E0 represents CLS instruction.
// CLS instruction clears the display (c.pixelBuffer)
func (c *CHIP8) op00E0() {
	clear(c.pixelBuffer[:])
}

// op00EE represents the RET instruction.
// RET pulls address from CHIP8.stack by decrementing CHIP8.sp and then sets CHIP8.pc to that address.
// This effectively resets instruction stream back to just after the CALL instruction.
func (c *CHIP8) op00EE() {
	c.sp--
	c.pc = c.stack[c.sp]
}

// op1nnn represents the JP <address NNN>.
// Jump is executed by setting CHIP8.pc to that address.
// Unlike a CALL a JP does not need to store PC to stack
func (c *CHIP8) op1nnn() {
	address := c.opcode & 0x0FFF // Mask with 0x0FFF to extract 12 lower bits, i.e the address to jump to
	c.pc = address
}

// op2nnn represents a CALL instruction.
// A CALL instruction stores the CHIP8.pc onto the CHIP8.stack before moving CHIP8.pc to address nnn.
func (c *CHIP8) op2nnn() {
	address := c.opcode & 0x0FFF
	c.stack[c.sp] = c.pc // Store current address (next insturction after this CALL)
	c.sp++               // Increment the stack pointer
	c.pc = address       // go to address NNN
}

// op3xkk skips next instruction if CHIP8.registers[Vx] == KK.
// It does so by incrementing the CHIP8.pc by two in positive branch.
func (c *CHIP8) op3xkk() {
	vx := (c.opcode & 0x0F00) >> 8    // Mask out the Vx register - The correct register V0 to VF
	cByte := uint8(c.opcode & 0x00FF) // mask out the byte
	if c.registers[vx] == cByte {
		c.pc += 2
	}
}

// op4xkk skips the next instruction if VX != KK.
// This opcode is the opposite of CHIP8.op3xkk
func (c *CHIP8) op4xkk() {
	vx := (c.opcode & 0x0F00) >> 8
	cByte := uint8(c.opcode & 0x00FF)
	if c.registers[vx] != cByte {
		c.pc += 2
	}
}

// op5xy0 skips the next instruction if Vx == Vy.
// This instruction is similar to CHIP8.op3xkk
func (c *CHIP8) op5xy0() {
	vx := (c.opcode & 0x0F00) >> 8
	vy := (c.opcode & 0x00F0) >> 4
	if c.registers[vx] == c.registers[vy] {
		c.pc += 2
	}
}

// op6xkk sets register Vx to KK
func (c *CHIP8) op6xkk() {
	vx := (c.opcode & 0x0F00) >> 8
	cByte := uint8(c.opcode & 0x00FF)
	c.registers[vx] = cByte
}

// op7xkk adds kk to register Vx and stores the result in register Vx
func (c *CHIP8) op7xkk() {
	vx := (c.opcode & 0x0F00) >> 8
	cByte := uint8(c.opcode & 0x00FF)
	c.registers[vx] += cByte
}

// op8xy0 sets register Vx to value of register Vy
func (c *CHIP8) op8xy0() {
	vx := (c.opcode & 0x0F00) >> 8
	vy := (c.opcode & 0x00F0) >> 4
	c.registers[vx] = c.registers[vy]
}

// op8xy1 sets register Vx to OR value of Vx | Vy
func (c *CHIP8) op8xy1() {
	vx := (c.opcode & 0x0F00) >> 8
	vy := (c.opcode & 0x00F0) >> 4
	c.registers[vx] |= c.registers[vy]
}

// op8xy2 sets register Vx to AND value of Vx & Vy
func (c *CHIP8) op8xy2() {
	vx := (c.opcode & 0x0F00) >> 8
	vy := (c.opcode & 0x00F0) >> 4
	c.registers[vx] &= c.registers[vy]
}

// op8xy3 sets register Vx to XOR value of Vx ^ Vy
func (c *CHIP8) op8xy3() {
	vx := (c.opcode & 0x0F00) >> 8
	vy := (c.opcode & 0x00F0) >> 4
	c.registers[vx] ^= c.registers[vy]
}

// op8xy4 sets Vx to result of Vx = Vx + Vy and VF to 1 (carry) if result is bigger than 8 bits (i.e 255).
// The low 8-bits of the result are stored in Vx.
func (c *CHIP8) op8xy4() {
	vx := (c.opcode & 0x0F00) >> 8
	vy := (c.opcode & 0x00F0) >> 4
	sum := c.registers[vx] + c.registers[vy]
	if sum > 255 {
		c.registers[0xF] = 1 // If sum was bigger than 255, VF is set to 1 to indicate carry
	} else {
		c.registers[0xF] = 0 // Otherwise VF is set to 0 to indicate no carry
	}
	c.registers[vx] = sum & 0xFF // Store only the low 8-bits of sum back into Vx
}

// op8xy5 sets Vx to result of Vx - Vy.
// VF is set according to the following logic:
// Vx > Vy -> VF is set to 1, otherwise to 0
func (c *CHIP8) op8xy5() {
	vx := (c.opcode & 0x0F00) >> 8
	vy := (c.opcode & 0x00F0) >> 4
	if c.registers[vx] > c.registers[vy] {
		c.registers[0xF] = 1 // Indicate there was no borrowing in VF
	} else {
		c.registers[0xF] = 0 // We had to borrow
	}
	c.registers[vx] -= c.registers[vy]
}

// op8xy6 does a right shift on register Vx.
// Lest significant bit of Vx is stored to register VF pre-operation.
func (c *CHIP8) op8xy6() {
	vx := (c.opcode & 0x0F00) >> 8
	// Store LSB of Vx into VF
	c.registers[0xF] = c.registers[vx] & 0x1
	c.registers[vx] >>= 1
}

// op8xy7 does Vy - Vx and stores result back into Vx.
// VF is set according to the following logic:
// Vy > Vx -> VF = 1
// Otherwise VF = 0.
// This instruction is similar to CHIP8.op8xy5
func (c *CHIP8) op8xy7() {
	vx := (c.opcode & 0x0F00) >> 8
	vy := (c.opcode & 0x00F0) >> 4
	if c.registers[vy] > c.registers[vx] {
		c.registers[0xF] = 1 // Set VF to 1 to indicate no borrow
	} else {
		c.registers[0xF] = 0 // Set VF to 0 to indicate we had to borrow
	}
	c.registers[vx] = c.registers[vy] - c.registers[vx]
}

// op8xyE does a left shift on register Vx.
// Most significant bit of Vx is stored to register VF pre-operation.
// This instruction is similar to CHIP8.op8xy6.
func (c *CHIP8) op8xyE() {
	vx := (c.opcode & 0x0F00) >> 8
	// Save MSB of Vx into register VF
	c.registers[0xF] = (c.registers[vx] & 0x80) >> 7
	c.registers[vx] <<= 1
}

// op9xy0 skips next instruction if Vx != Vy
// This instruction is similar to CHIP8.op5xy0.
func (c *CHIP8) op9xy0() {
	vx := (c.opcode & 0x0F00) >> 8
	vy := (c.opcode & 0x00F0) >> 4
	if c.registers[vx] != c.registers[vy] {
		c.pc += 2
	}
}

// opANNN sets CHIP8.indexReg to address NNN
func (c *CHIP8) opANNN() {
	address := c.opcode & 0x0FFF
	c.indexReg = address
}

// opBNNN jumps to addres NNN + V0
func (c *CHIP8) opBNNN() {
	address := c.opcode & 0x0FFF
	c.pc = address + uint16(c.registers[0])
}

// opCxkk sets register Vx to result of random byte and KK (Vx = rndByt & KK).
func (c *CHIP8) opCxkk() {
	vx := (c.opcode & 0x0F00) >> 8
	cByte := uint8(c.opcode & 0x00FF)
	c.registers[vx] = c.randByte() & cByte
}

// opDxyn displays n-byte sprite starting at memory location I at (Vx, Vy), set VF = collision.
func (c *CHIP8) opDxyn() {
	vx := (c.opcode & 0x0F00) >> 8
	vy := (c.opcode & 0x00F0) >> 4
	height := c.opcode & 0x000F // n in the instruction represents the height

	xpos := uint16(c.registers[vx] % videoWidth)
	ypos := uint16(c.registers[vy] % videoHeight)

	// Start VF with no collision
	c.registers[0xF] = 0

	for row := uint16(0); row < height; row++ {
		spriteByte := c.memory[c.indexReg+row]

		for col := uint16(0); col < 8; col++ {
			spritePixel := spriteByte & (0x80 >> col)

			pixelX := xpos + col
			pixelY := ypos + row

			// Prevent index out of bounds if the sprite draws off the edge
			if pixelX >= uint16(videoWidth) || pixelY >= uint16(videoHeight) {
				continue
			}

			bufferIndex := (pixelY * uint16(videoWidth)) + pixelX

			// If the sprite pixel is "on" (not 0)
			if spritePixel != 0 {
				// Collision check
				if c.pixelBuffer[bufferIndex] == 0xFFFFFFFF {
					c.registers[0xF] = 1
				}
				// XOR the pixel
				c.pixelBuffer[bufferIndex] ^= 0xFFFFFFFF
			}
		}
	}
}

// opEx9E skips next instruction if key with the value of Vx is pressed
func (c *CHIP8) opEx9E() {
	vx := (c.opcode & 0x0F00) >> 8
	key := c.registers[vx]
	if c.keypad[key] != 0 {
		c.pc += 2
	}
}

// opExA1 skips next instruction if key with value of Vx is not pressed.
// This instruction is opposite to CHIP8.opEx9E.
func (c *CHIP8) opExA1() {
	vx := (c.opcode & 0x0F00) >> 8
	key := c.registers[vx]
	if c.keypad[key] == 0 {
		c.pc += 2
	}
}

// opFx07 sets Vx to value of CHIP8.delayTimer.
func (c *CHIP8) opFx07() {
	vx := (c.opcode & 0x0F00) >> 8
	c.registers[vx] = c.delayTimer
}

// opFx0A waits for a key press and after getting a key press, the result is stored into Vx.
// We ""wait"" by decrementhing CHIP8.pc by two until we get a valid key press.
// This effectivly loops the instruction until there is a valid key press.
func (c *CHIP8) opFx0A() {
	vx := (c.opcode & 0x0F00) >> 8

	// Loop through all 16 possible keys
	for i := uint8(0); i < 16; i++ {
		// If a key is currently pressed
		if c.keypad[i] != 0 {
			c.registers[vx] = i
			return
		}
	}

	// If we finish the loop and NO key was pressed, decrement the PC.
	// Because the main loop will increment the PC by 2 after this instruction,
	// subtracting 2 here effectively creates an infinite loop, "pausing"
	// the emulator on this instruction until a key is finally pressed.
	c.pc -= 2
}

// opFx15 sets CHIP8.delayTimer to value of Vx.
func (c *CHIP8) opFx15() {
	vx := (c.opcode & 0x0F00) >> 8
	c.delayTimer = c.registers[vx]
}

// opFx18 sets CHIP8.soundTimer to value of Vx
func (c *CHIP8) opFx18() {
	vcx := (c.opcode & 0x0F00) >> 8
	c.soundTimer = c.registers[vcx]
}

// opFx1E sets CHIP8.indexReg = CHIP8.indexReg + Vx.
func (c *CHIP8) opFx1E() {
	vx := (c.opcode & 0x0F00) >> 8
	c.indexReg += uint16(c.registers[vx])
}

// opFx29 sets CHIP8.indexReg to offset for one the builtin character sprites (fontest).
func (c *CHIP8) opFx29() {
	vx := (c.opcode & 0x0F00) >> 8
	digit := c.registers[vx]

	c.indexReg = uint16(fontsetStartAddress + (5 * digit))
}

// opFx33 stores BCD representation of Vx in memory at location CHIP8.indexReg, CHIP8.indexReg + 1 and CHIP8.indexReg + 2.
func (c *CHIP8) opFx33() {
	vx := c.registers[(c.opcode&0x0F00)>>8]
	// Ones place
	c.memory[c.indexReg+2] = vx % 10
	vx /= 10

	// Tens place
	c.memory[c.indexReg+1] = vx % 10
	vx /= 10

	// hundreds place
	c.memory[c.indexReg] = vx % 10
}

// opFx55 stores registers V0 through Vx in memory starting at location CHIP8.indexReg.
func (c *CHIP8) opFx55() {
	vx := (c.opcode & 0x0F00) >> 8
	for i := uint16(0); i <= vx; i++ {
		c.memory[c.indexReg+i] = c.registers[i]
	}
}

// opFx65 reads registers V0 through Vx from memory starting at location CHIP8.indexReg.
func (c *CHIP8) opFx65() {
	Vx := (c.opcode & 0x0F00) >> 8
	for i := uint16(0); i <= Vx; i++ {
		c.registers[i] = c.memory[c.indexReg+i]
	}
}
