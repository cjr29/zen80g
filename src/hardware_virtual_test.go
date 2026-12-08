//go:build !raspberrypi

package main

import "testing"

func TestConfigureDevicesUsesVirtualDevices(t *testing.T) {
	initialLEDState, err := configureDevices()
	if err != nil {
		t.Fatal(err)
	}
	if initialLEDState != 0 {
		t.Fatalf("initial LED state = %#02x, want 0", initialLEDState)
	}
	if leds == nil || switches == nil {
		t.Fatal("virtual LED and switch devices were not initialized")
	}
	if err := leds.On(0); err != nil {
		t.Fatal(err)
	}
	if got, err := leds.GetState(); err != nil || got != 1 {
		t.Fatalf("virtual LED state = %#02x, %v; want 1, nil", got, err)
	}
	if got, err := switches.Read(); err != nil || got != 0 {
		t.Fatalf("virtual switch state = %#02x, %v; want 0, nil", got, err)
	}
}
