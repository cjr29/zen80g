package devices

import (
	"fmt"
	"sync"

	"periph.io/x/conn/v3/i2c"
	"periph.io/x/conn/v3/i2c/i2creg"
	"periph.io/x/host/v3"
)

const (
	I2cDriver          = "/dev/i2c-1" // location of i2c driver in linux kernel
	LEDBlockAddress    = 0x0020       // LED outputs are active low
	SwitchBlockAddress = 0x0024       // switch inputs use internal pullups and are active low
	blockSize          = 8
)

// LED Block manages 8 LED status lights connected to a PCF8574 i2c controller board.
// Switch Block manages 8 switches connected to a PCF8574 i2c controller board.
// The LEDBlockDevice struct provides a thread-safe interface to the LED block,
// allowing for setting and clearing individual LEDs or all LEDs at once.
// It also supports interrupt handling for changes in the LED state.
// The SwitchBlock struct provides a thread-safe interface to the switch block,
// allowing for reading the state of individual switches. The switch inputs are active low,
// meaning that a switch is considered "on" when the corresponding input is low (0).

type LEDBlockDevice struct {
	mu           sync.RWMutex
	state        []byte
	outputWriter func(uint8)
	interrupt    *InterruptSource
}

type LEDBlock struct {
	device    *i2c.Dev
	mu        sync.Mutex
	state     byte
	interrupt *InterruptSource
	simulated bool
}

type SwitchBlock struct {
	device    *i2c.Dev
	mu        sync.Mutex
	state     byte
	simulated bool
}

var (
	bus      i2c.BusCloser
	leds     *LEDBlock
	switches *SwitchBlock
)

// ConfigureI2C initializes the periph host and opens the configured bus.
func ConfigureI2C() error {
	if _, err := host.Init(); err != nil {
		return fmt.Errorf("initialize periph host: %w", err)
	}

	newBus, err := i2creg.Open(I2cDriver)
	if err != nil {
		return fmt.Errorf("open I2C bus %q: %w", I2cDriver, err)
	}

	newLEDs := &LEDBlock{
		device: &i2c.Dev{Addr: LEDBlockAddress, Bus: newBus},
		state:  0xff,
	}

	if bus != nil {
		if err := bus.Close(); err != nil {
			if closeErr := newBus.Close(); closeErr != nil {
				return fmt.Errorf("close previous I2C bus: %w (also failed to close new I2C bus: %v)", err, closeErr)
			}
			return fmt.Errorf("close previous I2C bus: %w", err)
		}
	}

	bus = newBus
	leds = newLEDs
	switches = &SwitchBlock{device: &i2c.Dev{Addr: SwitchBlockAddress, Bus: newBus}}
	return nil
}

/********** Exported functions to access the LED and switch blocks **********/
func GetLEDBlock() *LEDBlock {
	return leds
}

func GetSwitchBlock() *SwitchBlock {
	return switches
}

// NewVirtualDevices creates in-memory LED and switch blocks for non-hardware builds.
func NewVirtualDevices() (*LEDBlock, *SwitchBlock) {
	return &LEDBlock{state: 0xff, simulated: true},
		&SwitchBlock{state: 0xff, simulated: true}
}

func (l *LEDBlock) SetInterruptSource(source *InterruptSource) {
	l.mu.Lock()
	l.interrupt = source
	l.mu.Unlock()
}

func (l *LEDBlock) OnAll() error {
	return l.WriteState(0x00)
}

func (l *LEDBlock) On(ledNumber int) error {
	if err := validateBlockNumber(ledNumber); err != nil {
		return fmt.Errorf("LED: %w", err)
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.writeStateLocked(l.state &^ (1 << ledNumber))
}

func (l *LEDBlock) OffAll() error {
	return l.WriteState(0xff)
}

func (l *LEDBlock) Off(ledNumber int) error {
	if err := validateBlockNumber(ledNumber); err != nil {
		return fmt.Errorf("LED: %w", err)
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.writeStateLocked(l.state | (1 << ledNumber))
}

// GetState reads the output pins and returns a bitmap where 1 means the LED is on.
func (l *LEDBlock) GetState() (uint8, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.simulated {
		return ^l.state, nil
	}

	var rawState [1]byte
	if err := l.device.Tx(nil, rawState[:]); err != nil {
		return 0, fmt.Errorf("read LED state: %w", err)
	}
	l.state = rawState[0]
	return ^rawState[0], nil
}

func (l *LEDBlock) WriteState(state byte) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.writeStateLocked(state)
}

func (l *LEDBlock) writeStateLocked(state byte) error {
	if !l.simulated {
		if err := l.device.Tx([]byte{state}, nil); err != nil {
			return fmt.Errorf("write LED state: %w", err)
		}
	}
	l.state = state
	return nil
}

func (s *SwitchBlock) getState(switchNumber int) (bool, error) {
	if err := validateBlockNumber(switchNumber); err != nil {
		return false, fmt.Errorf("switch: %w", err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.simulated {
		return s.state&(1<<switchNumber) == 0, nil
	}
	var state [1]byte
	if err := s.device.Tx(nil, state[:]); err != nil {
		return false, fmt.Errorf("read switch state: %w", err)
	}
	return state[0]&(1<<switchNumber) == 0, nil
}

// Read returns the switch bitmap with 1 bits for switches that are on.
func (s *SwitchBlock) Read() (uint8, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.simulated {
		return ^s.state, nil
	}
	var state [1]byte
	if err := s.device.Tx(nil, state[:]); err != nil {
		return 0, fmt.Errorf("read switch state: %w", err)
	}
	return ^state[0], nil
}

func validateBlockNumber(number int) error {
	if number < 0 || number >= blockSize {
		return fmt.Errorf("number %d is out of range; expected 0 to %d", number, blockSize-1)
	}
	return nil
}
