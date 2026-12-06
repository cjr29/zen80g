package main

import "testing"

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
