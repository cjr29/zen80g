package uifunctions

import (
	"testing"

	"github.com/rivo/tview"

	"github.com/cjr29/zen80g/src/devices"
	"github.com/ha1tch/zen80/memory"
	"github.com/ha1tch/zen80/z80"
)

func TestTerminalInputDrivesInterruptUntilBufferDrained(t *testing.T) {
	controller := devices.NewInterruptController()
	cpu := z80.New(memory.NewRAM(), controller)
	active := false

	updateTerminalInterrupt(cpu, controller, &active)
	if cpu.INT || active {
		t.Fatal("terminal input should not interrupt before Enter submits a line")
	}

	controller.QueueTerminalLine("A")
	updateTerminalInterrupt(cpu, controller, &active)
	if !cpu.INT || !active {
		t.Fatal("submitted terminal line should assert the interrupt")
	}
	controller.In(0)
	controller.In(0)
	updateTerminalInterrupt(cpu, controller, &active)
	if cpu.INT || active {
		t.Fatal("drained input should deassert the terminal interrupt")
	}
}

func TestZ80OutWritesAccumulatorToTerminal(t *testing.T) {
	mem := memory.NewRAM()
	controller := devices.NewInterruptController()
	status := tview.NewTextView()
	output := NewTerminalOutputWriter(status)
	controller.SetTerminalOutputHandler(output.WriteCharacter)
	mem.Load(0x0100, []uint8{0xD3, 0x00}) // OUT (0),A
	cpu := z80.New(mem, controller)
	cpu.PC = 0x0100
	cpu.A = 'Z'

	cpu.Step()
	if got, want := status.GetText(true), "Z"; got != want {
		t.Fatalf("terminal text = %q, want %q", got, want)
	}
}
