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

	There are four devices that can generate interrupts: the terminal/keyboard (z80 port 0),
	the timer (z80 port 1), the LEDBlock (z80 port 2), and
	the 8-switch panel input (z80 port 3).

	Interrupt priorities are determined by the order in which the devices are registered with the interrupt controller.
	Interrupt priorities are in this order, with first priority on top:
	1. Terminal/Keyboard (z80 port 0)
	2. Timer (z80 port 1)
	3. LEDBlock (z80 port 2)
	4. 8-switch panel input (z80 port 3)

	I virtual devices are added, such as mass storage, etc., they can be added to the interrupt controller
	in the order of their priority, with the highest priority device registered first.
*/

const (
	// The address of the interrupt service routine for the demo program.
	interruptVectorTable = 0x0100
	// The interrupt vector for the demo program.
	vector = 0x00
)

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
	// ledController := devices.NewLEDBlockController()
	// switchController := devices.NewSwitchBlockController()
	cpu = z80.New(mem, interruptController)
	// Set Interrupt Mode to Mode 2, and Interrupt Vector to 0x01 (default)
	cpu.IM = 2
	cpu.I = vector
	if err := interruptController.InstallMode2Handler(mem, cpu.I, vector, interruptVectorTable); err != nil {
		log.Fatal(err)
	}
	if _, err := interruptController.RegisterDevice("terminal", vector, 0x00, 0x00, terminalDevice); err != nil {
		log.Fatal(err)
	}
}
