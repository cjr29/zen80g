package main

import (
	"bytes"
	"errors"
	"log"
	"strings"
	"testing"

	"github.com/ha1tch/zen80/memory"
	"github.com/ha1tch/zen80/z80"

	"github.com/cjr29/zen80g/src/devices"
)

type testLEDStateReader struct {
	state uint8
	err   error
	calls int
}

func (r *testLEDStateReader) GetState() (uint8, error) {
	r.calls++
	return r.state, r.err
}

func TestINFromStatusLEDPortLoadsStateIntoA(t *testing.T) {
	mem := memory.NewRAM()
	mem.Load(0, []uint8{0xDB, uint8(statusLEDsPort)}) // IN A,(STATUSLEDS_PORT)

	controller := devices.NewInterruptController()
	leds := &testLEDStateReader{state: 0xA5}
	registerStatusLEDReadHandler(controller, leds)

	cpu := z80.New(mem, controller)
	cpu.Step()

	if cpu.A != leds.state {
		t.Fatalf("A after IN = %#02x, want %#02x", cpu.A, leds.state)
	}
	if leds.calls != 1 {
		t.Fatalf("GetState calls = %d, want 1", leds.calls)
	}
}

func TestStatusLEDPortLogsReadError(t *testing.T) {
	mem := memory.NewRAM()
	mem.Load(0, []uint8{0xDB, uint8(statusLEDsPort)})

	controller := devices.NewInterruptController()
	leds := &testLEDStateReader{err: errors.New("I2C unavailable")}
	registerStatusLEDReadHandler(controller, leds)

	var output bytes.Buffer
	originalWriter := log.Writer()
	log.SetOutput(&output)
	defer log.SetOutput(originalWriter)

	cpu := z80.New(mem, controller)
	cpu.Step()

	if cpu.A != 0 {
		t.Fatalf("A after failed GetState = %#02x, want returned state 0", cpu.A)
	}
	if leds.calls != 1 {
		t.Fatalf("GetState calls = %d, want 1", leds.calls)
	}
	if !strings.Contains(output.String(), "I2C unavailable") {
		t.Fatalf("logged error = %q, want it to contain the I2C error", output.String())
	}
}

func TestParseLEDNumber(t *testing.T) {
	tests := []struct {
		command string
		prefix  string
		want    int
	}{
		{command: "!!ledon4", prefix: "!!ledon", want: 4},
		{command: "!!ledoff5", prefix: "!!ledoff", want: 5},
	}

	for _, test := range tests {
		got, err := parseLEDNumber(test.command, test.prefix)
		if err != nil {
			t.Errorf("parseLEDNumber(%q, %q) error = %v", test.command, test.prefix, err)
			continue
		}
		if got != test.want {
			t.Errorf("parseLEDNumber(%q, %q) = %d, want %d", test.command, test.prefix, got, test.want)
		}
	}
}

func TestParseLEDNumberRejectsMalformedCommands(t *testing.T) {
	tests := []struct {
		command string
		prefix  string
	}{
		{command: "!!ledon", prefix: "!!ledon"},
		{command: "!!ledonx", prefix: "!!ledon"},
		{command: "!!ledoff", prefix: "!!ledoff"},
	}

	for _, test := range tests {
		if _, err := parseLEDNumber(test.command, test.prefix); err == nil {
			t.Errorf("parseLEDNumber(%q, %q) returned nil error", test.command, test.prefix)
		}
	}
}
