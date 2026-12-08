package devices

import (
	"errors"
	"testing"

	"periph.io/x/conn/v3/i2c"
	"periph.io/x/conn/v3/physic"
)

type fakeI2CBus struct {
	addresses []uint16
	writes    [][]byte
	readByte  byte
	err       error
}

func (b *fakeI2CBus) String() string { return "fake" }

func (b *fakeI2CBus) SetSpeed(physic.Frequency) error { return nil }

func (b *fakeI2CBus) Tx(address uint16, write, read []byte) error {
	if b.err != nil {
		return b.err
	}
	b.addresses = append(b.addresses, address)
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
	block := &LEDBlock{device: &i2c.Dev{Addr: LEDBlockAddress, Bus: bus}, state: 0xff}

	if err := block.On(0); err != nil {
		t.Fatal(err)
	}
	if err := block.On(7); err != nil {
		t.Fatal(err)
	}
	if err := block.Off(0); err != nil {
		t.Fatal(err)
	}
	if err := block.OffAll(); err != nil {
		t.Fatal(err)
	}
	if err := block.OnAll(); err != nil {
		t.Fatal(err)
	}

	want := [][]byte{{0xfe}, {0x7e}, {0x7f}, {0xff}, {0x00}}
	if len(bus.writes) != len(want) {
		t.Fatalf("got %d writes, want %d", len(bus.writes), len(want))
	}
	for i := range want {
		if bus.addresses[i] != LEDBlockAddress {
			t.Errorf("transaction %d address = %#x, want %#x", i, bus.addresses[i], LEDBlockAddress)
		}
		if len(bus.writes[i]) != 1 || bus.writes[i][0] != want[i][0] {
			t.Errorf("write %d = %v, want %v", i, bus.writes[i], want[i])
		}
	}
	if bus.writes[len(bus.writes)-1][0] != 0x00 {
		t.Fatalf("OnAll sent %#02x, want 0x00", bus.writes[len(bus.writes)-1][0])
	}
}

func TestLEDBlockGetStateReadsActiveLowOutputs(t *testing.T) {
	bus := &fakeI2CBus{readByte: 0xf6}
	block := &LEDBlock{device: &i2c.Dev{Addr: LEDBlockAddress, Bus: bus}, state: 0xff}

	got, err := block.GetState()
	if err != nil {
		t.Fatal(err)
	}
	if want := uint8(0x09); got != want {
		t.Fatalf("GetState() = %#02x, want %#02x", got, want)
	}
	if block.state != bus.readByte {
		t.Fatalf("cached output state = %#02x, want %#02x", block.state, bus.readByte)
	}
}

func TestLEDBlockDoesNotRequestInterruptWhenOutputLinesChange(t *testing.T) {
	bus := &fakeI2CBus{}
	block := &LEDBlock{device: &i2c.Dev{Addr: LEDBlockAddress, Bus: bus}, state: 0xff}
	controller := NewInterruptController()
	source, err := controller.RegisterInterruptSource("led-block", 0x02)
	if err != nil {
		t.Fatal(err)
	}
	block.SetInterruptSource(source)

	if err := block.WriteState(0xff); err != nil {
		t.Fatal(err)
	}
	if source.IsPending() {
		t.Fatal("writing the unchanged state requested an interrupt")
	}

	if err := block.WriteState(0xfe); err != nil {
		t.Fatal(err)
	}
	if source.IsPending() {
		t.Fatal("changing an LED output requested an interrupt")
	}

	bus.readByte = 0xfc
	if _, err := block.GetState(); err != nil {
		t.Fatal(err)
	}
	if source.IsPending() {
		t.Fatal("detecting a changed LED output state requested an interrupt")
	}
}

func TestI2CBlockMethodsValidateAndPropagateErrors(t *testing.T) {
	bus := &fakeI2CBus{}
	led := &LEDBlock{device: &i2c.Dev{Addr: LEDBlockAddress, Bus: bus}, state: 0xff}
	switches := &SwitchBlock{device: &i2c.Dev{Addr: SwitchBlockAddress, Bus: bus}}

	if err := led.On(8); err == nil {
		t.Fatal("on(8) returned nil error")
	}
	if _, err := switches.getState(-1); err == nil {
		t.Fatal("getState(-1) returned nil error")
	}

	bus.err = errors.New("bus failure")
	if err := led.OnAll(); err == nil {
		t.Fatal("onAll returned nil error on bus failure")
	}
	if _, err := led.GetState(); err == nil {
		t.Fatal("GetState returned nil error on bus failure")
	}
	if _, err := switches.getState(0); err == nil {
		t.Fatal("getState returned nil error on bus failure")
	}
}

func TestSwitchBlockGetStateUsesActiveLowInputs(t *testing.T) {
	bus := &fakeI2CBus{readByte: 0b11111101}
	block := &SwitchBlock{device: &i2c.Dev{Addr: SwitchBlockAddress, Bus: bus}}

	if active, err := block.getState(1); err != nil || !active {
		t.Fatalf("getState(1) = %t, %v; want true, nil", active, err)
	}
	if active, err := block.getState(0); err != nil || active {
		t.Fatalf("getState(0) = %t, %v; want false, nil", active, err)
	}
}

func TestSwitchBlockReadReturnsActiveLowBitmap(t *testing.T) {
	bus := &fakeI2CBus{readByte: 0b11110110}
	block := &SwitchBlock{device: &i2c.Dev{Addr: SwitchBlockAddress, Bus: bus}}

	got, err := block.Read()
	if err != nil {
		t.Fatal(err)
	}
	if want := uint8(0b00001001); got != want {
		t.Fatalf("Read() = %#02x, want %#02x", got, want)
	}
}

func TestVirtualDevicesKeepStateInMemory(t *testing.T) {
	leds, switches := NewVirtualDevices()
	if got, err := leds.GetState(); err != nil || got != 0 {
		t.Fatalf("initial LED state = %#02x, %v; want 0, nil", got, err)
	}
	if err := leds.On(2); err != nil {
		t.Fatal(err)
	}
	if got, err := leds.GetState(); err != nil || got != 1<<2 {
		t.Fatalf("LED state after On(2) = %#02x, %v; want %#02x, nil", got, err, 1<<2)
	}
	if err := leds.Off(2); err != nil {
		t.Fatal(err)
	}
	if got, err := switches.Read(); err != nil || got != 0 {
		t.Fatalf("initial switch state = %#02x, %v; want 0, nil", got, err)
	}
}
