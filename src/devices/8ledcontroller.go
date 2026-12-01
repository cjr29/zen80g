package devices

import "sync"

/*
	The LEDBBlock struct represents a block of 8 LEDs, where each LED can be individually controlled.
	These functions will be used by the zen80 MappedIO functions to read and write the state of the LEDs
	from the memory-mapped I/O space. The LEDBlock struct contains a status register that holds the state of each LED.
*/

type LEDBlock struct {
	// Block consists of 8 LEDs, each represented by a single bit in a byte.
	// A status register can be used to represent the state of the LEDs.
	mu             sync.RWMutex
	statusRegister byte // Each bit represents the state of an LED (1 = ON, 0 = OFF)
}

func (lb *LEDBlock) getLEDState() byte {
	lb.mu.Lock()
	// Return the current state of the LEDs as a byte.
	lb.mu.Unlock()
	return lb.statusRegister
}

func (lb *LEDBlock) setLEDState(state byte) {
	lb.mu.Lock()
	// Set the state of the LEDs based on the provided byte.
	lb.statusRegister = state
	lb.mu.Unlock()
}
