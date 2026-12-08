//go:build !raspberrypi

package main

import "github.com/cjr29/zen80g/src/devices"

func configureDevices() (uint8, error) {
	leds, switches = devices.NewVirtualDevices()
	return leds.GetState()
}

func startSwitchInterruptWatcher(func()) (func(), error) {
	return func() {}, nil
}
