package devices

import "sync"

// TerminalDevice provides line-buffered keyboard input and byte-oriented output.
type LEDBlockDevice struct {
	mu           sync.RWMutex
	input        []byte
	outputWriter func(uint8)
	interrupt    *InterruptSource
}

func NewLEDBlockDevice() *LEDBlockDevice {
	return &LEDBlockDevice{}
}

func (d *LEDBlockDevice) SetInterruptSource(source *InterruptSource) {
	d.mu.Lock()
	d.interrupt = source
	if len(d.input) > 0 && source != nil {
		source.Request()
	}
	d.mu.Unlock()
}

// HasInput reports whether unread keyboard characters remain.
func (d *LEDBlockDevice) HasInput() bool {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return len(d.input) > 0
}

// In reads one queued keyboard character.
func (d *LEDBlockDevice) In(_ uint16) uint8 {
	d.mu.Lock()
	defer d.mu.Unlock()
	if len(d.input) == 0 {
		return 0
	}

	character := d.input[0]
	d.input = d.input[1:]
	if len(d.input) == 0 && d.interrupt != nil {
		d.interrupt.Clear()
	}
	return character
}

// SetOutputHandler sets the callback for bytes written to the terminal port.
func (d *LEDBlockDevice) SetOutputHandler(handler func(uint8)) {
	d.mu.Lock()
	d.outputWriter = handler
	d.mu.Unlock()
}

// Out sends one byte written to the terminal port to its output handler.
func (d *LEDBlockDevice) Out(_ uint16, value uint8) {
	d.mu.RLock()
	handler := d.outputWriter
	d.mu.RUnlock()
	if handler != nil {
		handler(value)
	}
}
