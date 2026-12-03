package devices

// InterruptController routes I/O and arbitrates pending interrupts from devices.

import (
	"fmt"
	"sync"

	zen80io "github.com/ha1tch/zen80/io"
	"github.com/ha1tch/zen80/z80"
)

const defaultTerminalInputPort uint16 = 0x00
const defaultTerminalOutputPort uint16 = 0x00

var _ z80.InterruptController = (*InterruptController)(nil)

type InterruptController struct {
	*zen80io.MappedIO
	mu                     sync.RWMutex
	interruptVector        uint8
	mode0Instruction       []uint8
	terminalInput          []byte
	terminalInputPort      uint16
	terminalOutputPort     uint16
	terminalOutputHandler  func(uint8)
	interruptSources       []*InterruptSource
	interruptSourcesByName map[string]*InterruptSource
	terminalInterrupt      *InterruptSource
}

// InterruptSource represents one device's interrupt request and Mode 2 vector.
// Device sources are checked in registration order; the terminal source has
// lower priority than registered device sources.
type InterruptSource struct {
	controller *InterruptController
	name       string
	vector     uint8
	pending    bool
}

func NewInterruptController() *InterruptController {
	controller := &InterruptController{
		MappedIO:               zen80io.NewMappedIO(),
		interruptVector:        0x00,
		mode0Instruction:       []uint8{0xFF},
		terminalInputPort:      defaultTerminalInputPort,
		terminalOutputPort:     defaultTerminalOutputPort,
		interruptSourcesByName: make(map[string]*InterruptSource),
	}
	controller.terminalInterrupt = &InterruptSource{
		controller: controller,
		name:       "terminal",
	}
	controller.interruptSources = append(controller.interruptSources, controller.terminalInterrupt)
	controller.interruptSourcesByName[controller.terminalInterrupt.name] = controller.terminalInterrupt
	return controller
}

func (c *InterruptController) GetInterruptVector() uint8 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	for _, source := range c.interruptSources {
		if source.pending {
			return source.vector
		}
	}
	return c.interruptVector
}

func (c *InterruptController) SetInterruptVector(vector uint8) {
	c.mu.Lock()
	c.interruptVector = vector
	c.terminalInterrupt.vector = vector
	c.mu.Unlock()
}

// SetMode2Handler installs a Mode 2 handler and sets the default and terminal
// interrupt vector. Use InstallMode2Handler for additional device vectors.
func (c *InterruptController) SetMode2Handler(mem z80.MemoryInterface, iRegister, vector uint8, handlerAddress uint16) error {
	if err := c.InstallMode2Handler(mem, iRegister, vector, handlerAddress); err != nil {
		return err
	}
	c.SetInterruptVector(vector)
	return nil
}

// InstallMode2Handler installs a handler address for a vector without changing
// the controller's default vector.
func (c *InterruptController) InstallMode2Handler(mem z80.MemoryInterface, iRegister, vector uint8, handlerAddress uint16) error {
	if mem == nil {
		return fmt.Errorf("Mode 2 interrupt memory is nil")
	}

	tableAddress := uint16(iRegister)<<8 | uint16(vector&0xFE)
	mem.Write(tableAddress, uint8(handlerAddress))
	mem.Write(tableAddress+1, uint8(handlerAddress>>8))
	return nil
}

// RegisterInterruptSource adds an interrupting device. Earlier registrations
// have higher priority. The name must be unique; "terminal" is reserved.
func (c *InterruptController) RegisterInterruptSource(name string, vector uint8) (*InterruptSource, error) {
	if name == "" {
		return nil, fmt.Errorf("interrupt source name cannot be empty")
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	if _, exists := c.interruptSourcesByName[name]; exists {
		return nil, fmt.Errorf("interrupt source %q is already registered", name)
	}

	source := &InterruptSource{
		controller: c,
		name:       name,
		vector:     vector,
	}
	terminalIndex := len(c.interruptSources) - 1
	c.interruptSources = append(c.interruptSources, nil)
	copy(c.interruptSources[terminalIndex+1:], c.interruptSources[terminalIndex:])
	c.interruptSources[terminalIndex] = source
	c.interruptSourcesByName[name] = source
	return source, nil
}

// Request asserts this source's interrupt until Clear is called.
func (s *InterruptSource) Request() {
	s.controller.mu.Lock()
	s.pending = true
	s.controller.mu.Unlock()
}

// Clear deasserts this source's interrupt request.
func (s *InterruptSource) Clear() {
	s.controller.mu.Lock()
	s.pending = false
	s.controller.mu.Unlock()
}

// IsPending reports whether this source is currently requesting an interrupt.
func (s *InterruptSource) IsPending() bool {
	s.controller.mu.RLock()
	defer s.controller.mu.RUnlock()
	return s.pending
}

// HasPendingInterrupt reports whether any registered device is requesting an interrupt.
func (c *InterruptController) HasPendingInterrupt() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	for _, source := range c.interruptSources {
		if source.pending {
			return true
		}
	}
	return false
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
	c.terminalInterrupt.pending = true
	c.mu.Unlock()
}

// HasTerminalInput reports whether unread terminal characters remain.
func (c *InterruptController) HasTerminalInput() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.terminalInput) > 0
}

// SetTerminalInputPort selects the port used to read queued terminal input.
// Ports below 0x100 also match accesses with the same low byte.
func (c *InterruptController) SetTerminalInputPort(port uint16) {
	c.mu.Lock()
	c.terminalInputPort = port
	c.mu.Unlock()
}

// In returns the next queued character when the terminal input port is read.
func (c *InterruptController) In(port uint16) uint8 {
	c.mu.Lock()
	if !matchesPort(port, c.terminalInputPort) {
		c.mu.Unlock()
		return c.MappedIO.In(port)
	}
	if len(c.terminalInput) == 0 {
		c.mu.Unlock()
		return 0
	}
	character := c.terminalInput[0]
	c.terminalInput = c.terminalInput[1:]
	if len(c.terminalInput) == 0 {
		c.terminalInterrupt.pending = false
	}
	c.mu.Unlock()
	return character
}

// SetTerminalOutputPort selects the port whose writes are sent to the terminal handler.
// Ports below 0x100 also match accesses with the same low byte.
func (c *InterruptController) SetTerminalOutputPort(port uint16) {
	c.mu.Lock()
	c.terminalOutputPort = port
	c.mu.Unlock()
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
	c.mu.RLock()
	if !matchesPort(port, c.terminalOutputPort) {
		c.mu.RUnlock()
		c.MappedIO.Out(port, value)
		return
	}
	handler := c.terminalOutputHandler
	c.mu.RUnlock()
	if handler != nil {
		handler(value)
	}
}

func matchesPort(accessPort, configuredPort uint16) bool {
	return accessPort == configuredPort || (configuredPort < 0x100 && accessPort&0xFF == configuredPort)
}
