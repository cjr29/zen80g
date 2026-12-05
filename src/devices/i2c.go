package devices

import (
	"fmt"
	"io"
	"sync"

	"periph.io/x/conn/v3/i2c"
	"periph.io/x/conn/v3/i2c/i2creg"
	"periph.io/x/host/v3"
)

const (
	I2cDriver          = "/dev/i2c-1" // location of i2c driver in linux kernel
	LEDBlockAddress    = 0x0020       // LED outputs are active low
	SwitchBlockAddress = 0x0021       // switch inputs use internal pullups and are active low
	blockSize          = 8
)

type ledBlock struct {
	device *i2c.Dev
	mu     sync.Mutex
	state  byte
}

type switchBlock struct {
	device *i2c.Dev
}

var (
	bus      i2c.BusCloser
	leds     *ledBlock
	switches *switchBlock
)

// ConfigureI2C initializes the periph host, opens the configured bus, and
// turns off all LEDs before making the devices available.
func ConfigureI2C() error {
	if _, err := host.Init(); err != nil {
		return fmt.Errorf("initialize periph host: %w", err)
	}

	newBus, err := i2creg.Open(I2cDriver)
	if err != nil {
		return fmt.Errorf("open I2C bus %q: %w", I2cDriver, err)
	}

	newLEDs := &ledBlock{
		device: &i2c.Dev{Addr: LEDBlockAddress, Bus: newBus},
		state:  0xff,
	}
	if err := newLEDs.OffAll(); err != nil {
		if closeErr := newBus.Close(); closeErr != nil {
			return fmt.Errorf("initialize LED block: %w (also failed to close I2C bus: %v)", err, closeErr)
		}
		return fmt.Errorf("initialize LED block: %w", err)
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
	switches = &switchBlock{device: &i2c.Dev{Addr: SwitchBlockAddress, Bus: newBus}}
	return nil
}

/********** Exported functions to access the LED and switch blocks **********/
func GetLEDBlock() *ledBlock {
	return leds
}

func GetSwitchBlock() *switchBlock {
	return switches
}

func (l *ledBlock) OnAll() error {
	return l.writeState(0x00)
}

func (l *ledBlock) On(ledNumber int) error {
	if err := validateBlockNumber(ledNumber); err != nil {
		return fmt.Errorf("LED: %w", err)
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.writeStateLocked(l.state &^ (1 << ledNumber))
}

func (l *ledBlock) OffAll() error {
	return l.writeState(0xff)
}

func (l *ledBlock) Off(ledNumber int) error {
	if err := validateBlockNumber(ledNumber); err != nil {
		return fmt.Errorf("LED: %w", err)
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.writeStateLocked(l.state | (1 << ledNumber))
}

func (l *ledBlock) writeState(state byte) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.writeStateLocked(state)
}

func (l *ledBlock) writeStateLocked(state byte) error {
	n, err := l.device.Write([]byte{state})
	if err != nil {
		return fmt.Errorf("write LED state: %w", err)
	}
	if n != 1 {
		return fmt.Errorf("write LED state: %w", io.ErrShortWrite)
	}
	l.state = state
	return nil
}

func (s *switchBlock) getState(switchNumber int) (bool, error) {
	if err := validateBlockNumber(switchNumber); err != nil {
		return false, fmt.Errorf("switch: %w", err)
	}
	var state [1]byte
	if err := s.device.Tx(nil, state[:]); err != nil {
		return false, fmt.Errorf("read switch state: %w", err)
	}
	return state[0]&(1<<switchNumber) == 0, nil
}

func validateBlockNumber(number int) error {
	if number < 0 || number >= blockSize {
		return fmt.Errorf("number %d is out of range; expected 0 to %d", number, blockSize-1)
	}
	return nil
}
