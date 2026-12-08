//go:build raspberrypi

package main

import (
	"fmt"

	"github.com/cjr29/zen80g/src/devices"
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
