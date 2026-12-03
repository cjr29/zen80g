package devices

/*
	interruptcontroller.go implements a Z80 interrupt controller that handles terminal input and output.
	It provides methods to set the interrupt vector, mode 0 instruction, and terminal output handler.
	It also queues terminal input lines and returns the next queued character when the terminal input port is read.
*/

import (
	"fmt"
	"sync"

	zen80io "github.com/ha1tch/zen80/io"
	"github.com/ha1tch/zen80/z80"
)

const terminalInputPort uint8 = 0x00
const terminalOutputPort uint8 = 0x00

var _ z80.InterruptController = (*InterruptController)(nil)

type InterruptController struct {
	*zen80io.MappedIO
	mu                    sync.RWMutex
	interruptVector       uint8
	mode0Instruction      []uint8
	terminalInput         []byte
	terminalOutputHandler func(uint8)
}

func NewInterruptController() *InterruptController {
	return &InterruptController{
		MappedIO:         zen80io.NewMappedIO(),
		interruptVector:  0x00,
		mode0Instruction: []uint8{0xFF},
	}
}

func (c *InterruptController) GetInterruptVector() uint8 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.interruptVector
}

func (c *InterruptController) SetInterruptVector(vector uint8) {
	c.mu.Lock()
		c.interruptVector = vector
		c.mu.Unlock()
}

// SetMode2Handler sets the interrupting device's vector and installs its
// handler address in the Z80's Mode 2 vector table.
func (c *InterruptController) SetMode2Handler(mem z80.MemoryInterface, iRegister, vector uint8, handlerAddress uint16) error {
	if mem == nil {
		return fmt.Errorf("Mode 2 interrupt memory is nil")
	}

	tableAddress := uint16(iRegister)<<8 | uint16(vector&0xFE)
	mem.Write(tableAddress, uint8(handlerAddress))
	mem.Write(tableAddress+1, uint8(handlerAddress>>8))
	c.SetInterruptVector(vector)
	return nil
}

func (c *InterruptController) GetMode0Instruction() []uint8 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return append([]uint8(nil), c.mode0Instruction...)
}

func (c *InterruptController) SetMode0Instruction(instruction []uint8) error {
	if len(instruction) < 1 || len(instruction) > 4 {
		return fmt.Errorf("mode 0 interrupt instruction must contain 1 to 4 bytes, got %d", len(instruction))
	}

	c.mu.Lock()
	c.mode0Instruction = append([]uint8(nil), instruction...)
	c.mu.Unlock()
	return nil
}

// QueueTerminalLine queues a complete terminal line, including its line feed.
func (c *InterruptController) QueueTerminalLine(line string) {
	input := append([]byte(line), '\n')
	c.mu.Lock()
	c.terminalInput = append(c.terminalInput, input...)
	c.mu.Unlock()
}

// HasTerminalInput reports whether unread terminal characters remain.
func (c *InterruptController) HasTerminalInput() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.terminalInput) > 0
}

// In returns the next queued character when the terminal input port is read.
func (c *InterruptController) In(port uint16) uint8 {
	if uint8(port) != terminalInputPort {
		return c.MappedIO.In(port)
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.terminalInput) == 0 {
		return 0
	}
	character := c.terminalInput[0]
	c.terminalInput = c.terminalInput[1:]
	return character
}

// SetTerminalOutputHandler sets the function called for each byte written to
// the terminal output port.
func (c *InterruptController) SetTerminalOutputHandler(handler func(uint8)) {
	c.mu.Lock()
	c.terminalOutputHandler = handler
	c.mu.Unlock()
}

// Out sends one byte written to the terminal output port to its handler.
func (c *InterruptController) Out(port uint16, value uint8) {
	if uint8(port) != terminalOutputPort {
		c.MappedIO.Out(port, value)
		return
	}

	c.mu.RLock()
	handler := c.terminalOutputHandler
	c.mu.RUnlock()
	if handler != nil {
		handler(value)
	}
}
