package main

import (
	"log"

	"github.com/ha1tch/zen80/memory"
	"github.com/ha1tch/zen80/z80"

	"github.com/cjr29/zen80g/src/devices"
)

/*
	configurecpu.go
	This file contains the code that initializes the I/O devices and the interrupt controller for the Zen80 simulator.
	It sets up the terminal input and output ports, registers the terminal interrupt source, and
	configures the interrupt vector for the monitor program.

	The InterruptSource array is used to manage the interrupt sources for the Zen80 CPU,
	allowing the simulator to handle interrupts from various devices in a prioritized manner.
	It is passed to the CPU's interrupt controller to enable proper interrupt handling during execution.

	Interrupt vectors are reserved for four device sources: the terminal/keyboard (z80 port 1),
	the timer (z80 port 0), the LEDBlock (z80 port 2), and
	the 8-switch panel input (z80 port 3).
	LEDBlock status changes do not request an interrupt.

	Interrupt priorities are determined by the order in which the devices are registered with the interrupt controller.
	Interrupt priorities are in this order, with first priority on top:
	1. Timer (z80 port 0)
	2. Terminal/Keyboard (z80 port 1)
	3. LEDBlock (z80 port 2)
	4. 8-switch panel input (z80 port 3)

	I virtual devices are added, such as mass storage, etc., they can be added to the interrupt controller
	in the order of their priority, with the highest priority device registered first.
*/

const (
	interruptVectorTable uint16 = 0x0100
	timerVector          uint8  = 0x00
	terminalVector       uint8  = 0x02
	ledBlockVector       uint8  = 0x04
	switchBlockVector    uint8  = 0x06
	terminalInPort       uint16 = 0x00
	terminalOutPort      uint16 = 0x00
	ledBlockInPort       uint16 = 0x01
	ledBlockOutPort      uint16 = 0x01
	switchBlockInPort    uint16 = 0x02
	switchBlockOutPort   uint16 = 0x02
	statusLEDsPort       uint16 = 0x02
)

type ledStateReader interface {
	GetState() (uint8, error)
}

var (
	cpu                 *z80.Z80
	mem                 *memory.RAM
	interruptController *devices.InterruptController
	terminalDevice      *devices.TerminalDevice
)

func configureCPU() {
	// Create memory and I/O
	mem = memory.NewRAM()
	interruptController = devices.NewInterruptController()
	terminalDevice = devices.NewTerminalDevice()
	cpu = z80.New(mem, interruptController)
	// Mode 2 uses I as the high byte of the vector-table address.
	cpu.IM = 2
	cpu.I = uint8(interruptVectorTable >> 8)
	// Register devices that can generate Mode 2 interrupts with the interrupt controller.
	if _, err := interruptController.RegisterDevice("terminal", terminalVector, terminalInPort, terminalOutPort, terminalDevice); err != nil {
		log.Fatal(err)
	}
	ledSource, err := interruptController.RegisterInterruptSource("led-block", ledBlockVector)
	if err != nil {
		log.Fatal(err)
	}
	if ledBlock := devices.GetLEDBlock(); ledBlock != nil {
		ledBlock.SetInterruptSource(ledSource)
	}
	if leds != nil {
		registerStatusLEDReadHandler(interruptController, leds)
	}
}

func registerStatusLEDReadHandler(controller *devices.InterruptController, ledBlock ledStateReader) {
	controller.RegisterReadHandler(statusLEDsPort, func(uint16) uint8 {
		state, err := ledBlock.GetState()
		if err != nil {
			log.Printf("Failed to read status LEDs from port %#02x: %v", statusLEDsPort, err)
		}
		return state
	})
}
