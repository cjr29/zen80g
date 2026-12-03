package devices

import "sync"
import zen80io "github.com/ha1tch/zen80/io"

/*
	The LEDBBlock struct represents a block of 8 LEDs, where each LED can be individually controlled.
	These functions will be used by the zen80 MappedIO functions to read and write the state of the LEDs
	from the memory-mapped I/O space. The LEDBlock struct contains a status register that holds the state of each LED.
	There is only one port address (0x01) for the LED block, and the state of the LEDs can be read or written to this port.
*/

const LEDPort uint8 = 0x01 // Z80 Port address for the LED block
const defaultStatus = 0xFF // Default state of the LED block, all LEDs off (bit = 1 is OFF, bit = 0 is ON)
var LEDBlkState byte = 0xFF // Initial state of the LED block, 8 bits 0-7 (all LEDs off, bit = 0 is ON, 1 is OFF)

type LEDBlockController struct {
	*zen80io.MappedIO
	mu              		sync.RWMutex
	portInputHandler 		func() uint8 // Function return the LED block port state when read
	portOutputHandler 		func(uint8) // Function to set the LED block port state when written to
}

// func NewLEDBlockController() *LEDBlockController {
// 	return &LEDBlockController{
// 		MappedIO:         zen80io.NewMappedIO(),
// 		,
// 		,
// 	}
// }

// In returns the next queued character when the LED Block port is read.
// func (c *LEDBlockController) In() uint8 {
// 	c.mu.Lock()
// 	defer c.mu.Unlock()
// 	LEDBlkState = c.MappedIO.In(LEDPort)
// 	return LEDBlkState
// }

// // Out sends one byte written to the terminal output port to its handler.
// func (c *LEDBlockController) Out(LEDPort uint8, value uint8) {
// 		c.mu.RLock()
// 		c.MappedIO.Out(LEDBlkState)
// 		c.mu.RUnlock()
// 		return
// 	}
// }

// func (c *LEDBlockController) GetLEDState() byte{
// 	c.RegisterReadHandler(0x10, func(port uint16) uint8 {
// 		fmt.Printf("Read from port 0x%04X\n", port)
// 		return 0x42
// 	})
// }

// func (c *LEDBlockController) SetLEDState(state byte){
// 	return
// }




// 	c.RegisterWriteHandler(0x11, func(port uint16, value uint8) {
// 		fmt.Printf("Write to port 0x%04X: 0x%02X\n", port, value)
// 	})

// 	// Simulate the emulator calling the I/O interface:
// 	value := io.In(0xAB10) // Falls back to the low-byte mapping at 0x10.
// 	fmt.Printf("Read returned: 0x%02X\n", value)

// 	io.Out(0xAB11, 0x55) // Also matches the low-byte mapping at 0x11.

// type LEDBlock struct {
// 	// Block consists of 8 LEDs, each represented by a single bit in a byte.
// 	// A status register can be used to represent the state of the LEDs.
// 	mu             sync.RWMutex
// 	statusRegister byte // Each bit represents the state of an LED (1 = ON, 0 = OFF)
// }

// func (lb *LEDBlock) getLEDState() byte {
// 	lb.mu.Lock()
// 	// Return the current state of the LEDs as a byte.
// 	lb.mu.Unlock()
// 	return lb.statusRegister
// }

// func (lb *LEDBlock) setLEDState(state byte) {
// 	lb.mu.Lock()
// 	// Set the state of the LEDs based on the provided byte.
// 	lb.statusRegister = state
// 	lb.mu.Unlock()
// }
