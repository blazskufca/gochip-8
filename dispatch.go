package main

type opFn func()

func (c *chip8) initTables() {
	null := c.opNull

	for i := range c.table {
		c.table[i] = null
	}
	for i := range c.table0 {
		c.table0[i] = null
		c.tableE[i] = null
	}
	for i := range c.table8 {
		c.table8[i] = null
	}
	for i := range c.tableF {
		c.tableF[i] = null
	}

	c.table[0x0] = c.dispatch0
	c.table[0x1] = c.op1nnn
	c.table[0x2] = c.op2nnn
	c.table[0x3] = c.op3xkk
	c.table[0x4] = c.op4xkk
	c.table[0x5] = c.dispatch5
	c.table[0x6] = c.op6xkk
	c.table[0x7] = c.op7xkk
	c.table[0x8] = c.dispatch8
	c.table[0x9] = c.dispatch9
	c.table[0xA] = c.opANNN
	c.table[0xB] = c.opBNNN
	c.table[0xC] = c.opCxkk
	c.table[0xD] = c.opDxyn
	c.table[0xE] = c.dispatchE
	c.table[0xF] = c.dispatchF

	c.table0[0xE0] = c.op00E0
	c.table0[0xEE] = c.op00EE

	c.table8[0x0] = c.op8xy0
	c.table8[0x1] = c.op8xy1
	c.table8[0x2] = c.op8xy2
	c.table8[0x3] = c.op8xy3
	c.table8[0x4] = c.op8xy4
	c.table8[0x5] = c.op8xy5
	c.table8[0x6] = c.op8xy6
	c.table8[0x7] = c.op8xy7
	c.table8[0xE] = c.op8xyE

	c.tableE[0xA1] = c.opExA1
	c.tableE[0x9E] = c.opEx9E

	c.tableF[0x07] = c.opFx07
	c.tableF[0x0A] = c.opFx0A
	c.tableF[0x15] = c.opFx15
	c.tableF[0x18] = c.opFx18
	c.tableF[0x1E] = c.opFx1E
	c.tableF[0x29] = c.opFx29
	c.tableF[0x33] = c.opFx33
	c.tableF[0x55] = c.opFx55
	c.tableF[0x65] = c.opFx65
}

func (c *chip8) dispatch0() {
	if c.opcode&0x0F00 != 0 {
		c.opNull()
		return
	}
	c.table0[c.opcode&0x00FF]()
}

func (c *chip8) dispatch5() {
	if c.opcode&0x000F != 0 {
		c.opNull()
		return
	}
	c.op5xy0()
}

func (c *chip8) dispatch8() { c.table8[c.opcode&0x000F]() }

func (c *chip8) dispatch9() {
	if c.opcode&0x000F != 0 {
		c.opNull()
		return
	}
	c.op9xy0()
}

func (c *chip8) dispatchE() { c.tableE[c.opcode&0x00FF]() }
func (c *chip8) dispatchF() { c.tableF[c.opcode&0x00FF]() }
