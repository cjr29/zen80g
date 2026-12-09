package main

import (
	"log"
	"sync"
	"time"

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
	defaultTimerInterval uint8  = 50
	terminalVector       uint8  = 0x02
	ledBlockVector       uint8  = 0x04
	switchBlockVector    uint8  = 0x06
	timerPort            uint16 = 0x00
	terminalInPort       uint16 = 0x01
	terminalOutPort      uint16 = 0x01
	ledBlockInPort       uint16 = 0x02
	ledBlockOutPort      uint16 = 0x02
	switchBlockInPort    uint16 = 0x03
	statusLEDsPort       uint16 = ledBlockInPort
)

type ledStateReader interface {
	GetState() (uint8, error)
}

type ledBlockIO interface {
	ledStateReader
	WriteState(byte) error
}

type switchStateReader interface {
	Read() (uint8, error)
}

type timerService struct {
	mu       sync.RWMutex
	interval uint8
	updates  chan uint8
	stop     chan struct{}
	done     chan struct{}
	stopOnce sync.Once
	source   *devices.InterruptSource
}

func newTimerService(source *devices.InterruptSource, interval uint8) *timerService {
	timer := &timerService{
		interval: interval,
		updates:  make(chan uint8, 1),
		stop:     make(chan struct{}),
		done:     make(chan struct{}),
		source:   source,
	}
	go timer.run()
	return timer
}

func (t *timerService) Interval() uint8 {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.interval
}

func (t *timerService) SetInterval(interval uint8) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.interval = interval
	select {
	case t.updates <- interval:
	default:
		select {
		case <-t.updates:
		default:
		}
		t.updates <- interval
	}
}

func (t *timerService) Stop() {
	t.stopOnce.Do(func() {
		close(t.stop)
		<-t.done
	})
}

func (t *timerService) run() {
	defer close(t.done)
	timer := time.NewTimer(timerDuration(t.Interval()))
	defer timer.Stop()
	timerC := timer.C

	for {
		select {
		case <-timerC:
			t.source.Request()
			interval := t.Interval()
			if interval == 0 {
				timerC = nil
			} else {
				timer.Reset(timerDuration(interval))
			}
		case interval := <-t.updates:
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			if interval == 0 {
				timerC = nil
			} else {
				timer.Reset(timerDuration(interval))
				timerC = timer.C
			}
		case <-t.stop:
			return
		}
	}
}

func timerDuration(interval uint8) time.Duration {
	return time.Duration(interval) * 10 * time.Millisecond
}

var (
	cpu                   *z80.Z80
	mem                   *memory.RAM
	interruptController   *devices.InterruptController
	terminalDevice        *devices.TerminalDevice
	switchInterruptSource *devices.InterruptSource
	timerServiceInstance  *timerService
)

func configureCPU() {
	if timerServiceInstance != nil {
		timerServiceInstance.Stop()
	}

	// Create memory and I/O
	mem = memory.NewRAM()
	interruptController = devices.NewInterruptController()
	terminalDevice = devices.NewTerminalDevice()
	switchInterruptSource = nil
	cpu = z80.New(mem, interruptController)
	// Mode 2 uses I as the high byte of the vector-table address.
	cpu.IM = 2
	cpu.I = uint8(interruptVectorTable >> 8)
	// Register devices that can generate Mode 2 interrupts with the interrupt controller.
	timerSource, err := interruptController.RegisterInterruptSource("timer", timerVector)
	if err != nil {
		log.Fatal(err)
	}
	timerServiceInstance = newTimerService(timerSource, defaultTimerInterval)
	registerTimerIO(interruptController, timerServiceInstance, timerSource)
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
		registerLEDBlockIO(interruptController, leds)
	}
	if switches != nil {
		switchInterruptSource, err = interruptController.RegisterInterruptSource("switch-block", switchBlockVector)
		if err != nil {
			log.Fatal(err)
		}
		registerSwitchBlockIO(interruptController, switches, switchInterruptSource)
	}
}

func registerTimerIO(controller *devices.InterruptController, timer *timerService, source *devices.InterruptSource) {
	controller.RegisterReadHandler(timerPort, func(uint16) uint8 {
		source.Clear()
		return timer.Interval()
	})
	controller.RegisterWriteHandler(timerPort, func(_ uint16, value uint8) {
		timer.SetInterval(value)
	})
}

func registerLEDBlockIO(controller *devices.InterruptController, ledBlock ledBlockIO) {
	registerStatusLEDReadHandler(controller, ledBlock)
	controller.RegisterWriteHandler(ledBlockOutPort, func(_ uint16, value uint8) {
		if err := ledBlock.WriteState(value); err != nil {
			log.Printf("Failed to write LED block to port %#02x: %v", ledBlockOutPort, err)
		}
	})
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

func registerSwitchBlockIO(controller *devices.InterruptController, switchBlock switchStateReader, source *devices.InterruptSource) {
	controller.RegisterReadHandler(switchBlockInPort, func(uint16) uint8 {
		state, err := switchBlock.Read()
		if err != nil {
			log.Printf("Failed to read switches from port %#02x: %v", switchBlockInPort, err)
		} else if source != nil {
			source.Clear()
		}
		return state
	})
}
