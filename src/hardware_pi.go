//go:build raspberrypi

package main

import (
	"fmt"
	"time"

	"github.com/cjr29/zen80g/src/devices"
	"periph.io/x/conn/v3/gpio"
	"periph.io/x/conn/v3/gpio/gpioreg"
)

func configureDevices() (uint8, error) {
	if err := devices.ConfigureI2C(); err != nil {
		return 0, fmt.Errorf("initialize I2C devices: %w", err)
	}
	leds = devices.GetLEDBlock()
	switches = devices.GetSwitchBlock()
	state, err := leds.GetState()
	if err != nil {
		return 0, fmt.Errorf("read LED state: %w", err)
	}
	return state, nil
}

func startSwitchInterruptWatcher(onFallingEdge func()) (func(), error) {
	if switchInterruptSource == nil {
		return nil, fmt.Errorf("switch interrupt source is not configured")
	}

	pin := gpioreg.ByName("GPIO12")
	if pin == nil {
		return nil, fmt.Errorf("GPIO12 is not available")
	}
	if err := pin.In(gpio.PullUp, gpio.FallingEdge); err != nil {
		return nil, fmt.Errorf("configure GPIO12 as pulled-up input: %w", err)
	}

	stopped := make(chan struct{})
	go func() {
		handleLow := func() {
			if pin.Read() != gpio.Low {
				return
			}
			switchInterruptSource.Request()
			onFallingEdge()
		}

		if pin.Read() == gpio.Low {
			handleLow()
		}
		for {
			if pin.WaitForEdge(200 * time.Millisecond) {
				select {
				case <-stopped:
					return
				default:
					handleLow()
				}
				continue
			}
			select {
			case <-stopped:
				return
			default:
			}
		}
	}()

	return func() {
		close(stopped)
	}, nil
}
