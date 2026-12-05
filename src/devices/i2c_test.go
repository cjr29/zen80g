package devices

import (
	"errors"
	"testing"

	"periph.io/x/conn/v3/i2c"
	"periph.io/x/conn/v3/physic"
)

type fakeI2CBus struct {
	writes   [][]byte
	readByte byte
	err      error
}

func (b *fakeI2CBus) String() string { return "fake" }

func (b *fakeI2CBus) SetSpeed(physic.Frequency) error { return nil }

func (b *fakeI2CBus) Tx(_ uint16, write, read []byte) error {
	if b.err != nil {
		return b.err
	}
	if write != nil {
		b.writes = append(b.writes, append([]byte(nil), write...))
	}
	if len(read) > 0 {
		read[0] = b.readByte
	}
	return nil
}

func TestLEDBlockWritesActiveLowBits(t *testing.T) {
	bus := &fakeI2CBus{}
	block := &ledBlock{device: &i2c.Dev{Addr: LEDBlockAddress, Bus: bus}, state: 0xff}

	if err := block.on(0); err != nil {
		t.Fatal(err)
	}
	if err := block.on(7); err != nil {
		t.Fatal(err)
	}
	if err := block.off(0); err != nil {
		t.Fatal(err)
	}
	if err := block.offAll(); err != nil {
		t.Fatal(err)
	}
	if err := block.onAll(); err != nil {
		t.Fatal(err)
	}

	want := [][]byte{{0xfe}, {0x7e}, {0x7f}, {0xff}, {0x00}}
	if len(bus.writes) != len(want) {
		t.Fatalf("got %d writes, want %d", len(bus.writes), len(want))
	}
	for i := range want {
		if len(bus.writes[i]) != 1 || bus.writes[i][0] != want[i][0] {
			t.Errorf("write %d = %v, want %v", i, bus.writes[i], want[i])
		}
	}
}

func TestI2CBlockMethodsValidateAndPropagateErrors(t *testing.T) {
	bus := &fakeI2CBus{}
	led := &ledBlock{device: &i2c.Dev{Addr: LEDBlockAddress, Bus: bus}, state: 0xff}
	switches := &switchBlock{device: &i2c.Dev{Addr: SwitchBlockAddress, Bus: bus}}

	if err := led.on(8); err == nil {
		t.Fatal("on(8) returned nil error")
	}
	if _, err := switches.getState(-1); err == nil {
		t.Fatal("getState(-1) returned nil error")
	}

	bus.err = errors.New("bus failure")
	if err := led.onAll(); err == nil {
		t.Fatal("onAll returned nil error on bus failure")
	}
	if _, err := switches.getState(0); err == nil {
		t.Fatal("getState returned nil error on bus failure")
	}
}

func TestSwitchBlockGetStateUsesActiveLowInputs(t *testing.T) {
	bus := &fakeI2CBus{readByte: 0b11111101}
	block := &switchBlock{device: &i2c.Dev{Addr: SwitchBlockAddress, Bus: bus}}

	if active, err := block.getState(1); err != nil || !active {
		t.Fatalf("getState(1) = %t, %v; want true, nil", active, err)
	}
	if active, err := block.getState(0); err != nil || active {
		t.Fatalf("getState(0) = %t, %v; want false, nil", active, err)
	}
}
