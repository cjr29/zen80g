# zen80g
zen80g is a terminal-based GUI implementation of the zen80 Z80 microprocessor simulator. 

This is a fictional computer built around a Z80 processor with 64K bytes of memory. The I/O map uses port 0 for a timer, port 1 for the terminal/keyboard, port 2 for the 8-LED status display, and port 3 for the 8-switch input array. The timer requests interrupt vector `0x00` at a default interval of 500 ms. Reading port 0 returns the interval in 10 ms units and acknowledges the interrupt; writing a byte sets the interval in those units. Writing zero disables periodic timer interrupts.

The Raspberry Pi build tasks compile with the `raspberrypi` build tag and use the physical I2C LED and switch blocks. All other builds use in-memory virtual devices and do not access I2C, including macOS and Linux builds. Build for physical hardware only on a Raspberry Pi with the I2C controller board connected.

For switch-block interrupts, connect its interrupt output to BCM GPIO12. The Raspberry Pi build configures GPIO12 as a pulled-up input and watches for a falling edge. Each edge updates the physical and on-screen LEDs from the switch state and requests Z80 interrupt vector `0x06`; the Z80 handler should read switch port `0x03` to acknowledge the request.

# Release Notes
v2.4.0 - Activated the switch block service. 8 switches connected to a PCF8574 controller will generate an interrupt to Raspberry Pi port GPIO12. The zen80g software will latch that interrupt until it is handled by the program or cleared by the program. Switch states are reflected in the status lights on the virtual panel in the UI.

v2.3.0 - Supports Mac via virtual devices rather than physical I2C hardware. Current build supports I2C devices on Raspberry Pi arm and arm64 only. All other builds use virtual devices.

v2.0.0 - Simulated I/O devices use port 0 for the timer, port 1 for the terminal/keyboard, port 2 for the 8-LED controller, and port 3 for the 8-switch input.

v1.0.0 - The main branch is a stable release of the GUI front-end to zen80 simulator. The dev branch is being used to work on new features, including simulators for I/O devices like mass storage, LEDs, and switches. I am also working on implementing a full multi-tasking custom OS on top of the simulator. The monitor.asm is the first step, serving as a "boot-loader" and simulated ROM-based monitor. That is still under development.

This is, after all, a hobby project!
# Credits
**zen80 emulator by [ha1tch](https://github.com/ha1tch/zen80)

**Terminal UI [tview](github.com/rivo/tview) open source code

**Z80 Assembler and Tools [z88dk](https://github.com/z88dk/z88dk)

# Project Summary
zen80g is a front-end to a Z80 8-bit mircorprocessor simulator. I'm using an excellent z80 simulator called zen80 written by [ha1tch](https://github.com/ha1tch/zen80.git), [website](https://ha1tch.github.io/zsp/projects/zen80/index.html).

Using a Z80 simulator is a nostalgic move by myself as I started my career in 1979 programming microcontrollers in Z80 assembly language and then moved on to programming Z80 based terminals by Wang Labs using PL/M-80 and assembly language. Yeah, I'm that old! Retired now, I like to play with retro tech. Go is my language of choice right now. It seems to have just the right mix of the simplicity of C and the structure of a higher level language without making things too complicated (I've used everything from Algol, CMS-2, FORTRAN, ADA, C, Pascal, Objective-C, Swift, to Java). Goroutines are especially interesting as they make it easy to implement threading.

You may notice I'm using **Simulator** instead of **Emulator**. I'm old-school, and back in the day when we were building and testing electronic systems, companies like Texas Instruments and Hewlett Packard sold expensive systems that could be used as pin-for-pin electrical signal compatible replacements for the actual microprocessor chips. These systems were what we knew as **emulators**. There were available software tools written in FORTRAN, Algol, Lisp. etc. that could provide reasonable simulation of assembled and linked object code in a hosted environment to assist in debugging and testing before burning up a real microprocessor. These were called **Simulators**. The difference is ingrained in me, and I'm maintaining the distinction in my project.

I'm doing this for fun and to contribute to the retro computing community. Feel free to borrow and change as you wish. Comments and suggestions are always welcome. Submit an Issue in GitHub. I'm always open to collaboration with others who enjoy retro microprocessors.

<img src="images/blockdiagram.png" alt="zen80g System Diagram" width="700">

# Operation
zen80g represents an imaginary Z80-based computer with a keyboard, display, eight input switches, and eight status lights. It has 64k bytes of memory.

The terminal input line at the bottom of the window has a ">" to indicate where to type. As the user presses Return, the line of text is queued to the simulator. It is parsed and one of three things can happen:
1) If the input string begins with a double exclamation "!!", the remaining characters are treated as a Directive to the simulator.
2) If the input string begins with a "#", the remaining characters are treated as a Command to the resident Z80 monitor preloaded in low memory.
3) Any other characters input following by a Return are simply echoed to the scrolling display.

## Directives (to simulator)
The following directives are available to the user:

| Directive | Description and Action |
| ---------------  |  ---------------------------------------- |
| !!Reset | Resets simulated CPU registers, memory, and ... |
| !!Run | Starts Z80 execution at the current Program Counter (PC) |
| !!Pause | Pauses Z80 execution after the current instruction |
| !!Step | Causes Z80 to get next instruction and execute it |
| !!Exit | Halts program and exits the Z80 simulator |
| !!ledon3 | Turns on (Green) status light 3 |
| !!ledoff3 | Turns off (Red) status light 3 |
| !!switches | Returns a byte from the switch controller, 0-Off 1-On |

## Commands (to Z80 monitor program)
[NOT YET IMPLEMENTED]
The following commands are available to the user to be passed to the Z80 monitor program:
| Command | Command and Action |
| ---------------  |  ---------------------------------------- |
| #d mmmm | (d)ump to the display the 256 bytes beginning at mmmm |
| #b mmmm | (b)reakpoint at the address mmmm |


# Design
Use the **Load at** field on the main screen to view or change the address for future program loads (default `0000`). Changing it does not move the program currently in memory. The **Display at** field changes the address shown in the memory view and remains independent of the program load address. The **Stack at** field changes the stack start address (i.e., bottom of stack) and updates the stack pointer (top of stack). The **PC** field sets the program counter immediately. The memory and stack panes are scrollable and will shrink and expand as you resize the main window. Use the **Load Program** button to load a raw Z80 binary from a file on the host at the selected program load address. A binary can also be loaded at startup with `-program <path>`. Be sure to provide the full path, not a relative path.

## Terminal Pane and Z80 Programs

The **Terminal** pane combines Z80 output and the input line in one scrolling transcript. Press Enter to submit and echo the complete line, raise the terminal input interrupt, and return to a blank prompt at the bottom.

There are two ways I could have gone with the terminal. One would be to simulate the Z80 implementing its own terminal handler where it constantly polls the terminal port for the next character and then takes action. The second is to assume that we have an existing terminal device that supplies lines of text terminated by a newline (0x0A) character and an interrupt to notify the processer it has input. The first way would be fun, but not real interesting. The second way gets the entire terminal out of the way and lets us write other code that does moe complex things while exercising the interrupt handling of the simulator. I chose the second methof, so that the keyboard entry can send commands to either the simulator (zen80g) or to the Z80 itself. Start a line with a '!!' bang-bang will send it all subsequent characters to the zen80g simulator for meta actions. Starting with a '#' hash character will send it and subsequent characters to the Z80 interrupt handler with a Mode 2 maskable interrupt. It is up to the Z80 to handle the parsing and actions commanded by the line. If neither lead character is provided, the line is just sent to the Z80 with an interrupt and it can do what it wants -- use it as input data, etc.

Enter ordinary text in the **Terminal Input** field and press Enter to submit the complete line. The submitted line can be either a Directive to the zen80 simulator or a Command to the simulated Z80 processor (typically a small  ROM monitor program always running waiting for interrupts). The input device raises a maskable interrupt only after Enter submits the line. The Z80 program running in the simulator reads a line of characters when it receives a Mode 2 interrupt and reads the terminal from I/O port `01` using `IN A,(1)`. Each submitted line, including an empty line, ends with line feed (`0x0A`). The Z80 interrupt handler should write (echo) the byte in A to the Terminal Output with `OUT (1),A`. Directives such as `!!run`, `!!pause`, `!!step`, `!!reset`, and `!exit` remain simulator commands and are not queued as text to the Z80. Therefore, simulator Directives do not generate an interrupt and are not seen by the Z80. Lines beginning with '#' are passed through to the Z80 code and should be handled as Commands to a simulated monitor in the Z80. All other keystrokes are passed on to the Z80 interrupt handler when Enter is pressed. A terminal input string passed to the Z80 always ends in a newline (0x0A), so it can be used to check for end of input by the interrupt handler. A sample z80 program with interrupt handler is provided in this distribution named **test1.asm**.

Since this is a GUI-based project, the main() function will be the user presentation with a grid-style layout on the terminal so it can be run without having a desktop environment. Button widgets on the GUI will support Single-Step, Run, and other zen80 functions. A section of the grid display will provide hex and ASCII inspection of the Z80 memory. Z80 register content will be updated in real-time. Memory, Register, and Stack panes are updated every 100 milliseconds. I'm adding the ability to load assembled object code from a file directly into the Z80 memory at a specified address. I will attempt to keep this project linked to the z80 project to take advantage of any updates it provides.

Builds are included for MacOS and 32-bit and 64-bit Raspberry Pi processors.

## Interrupt Timer
Implemented the timer service in configurecpu.go. It starts automatically at 500 ms, requests Z80 interrupt vector 0x00 each tick, and uses port 0 to read or set the interval in 10 ms units (5 = 50 ms). Writing 0 disables future ticks; reading port 0 acknowledges a pending timer interrupt.

The service is stopped when the simulator exits. Added timer tests and updated README.md. Standard, Raspberry Pi-tagged, and race-detector test suites all pass.

# Development Environment
Development is in Visual Studio Code on a MacBook Air M4 running macOS Golden Gate 27.x using go 1.27.x.

Z80 assembly code is cross-compiled using the open source tool [z88dk](https://github.com/z88dk/z88dk.git). Code is composed in VSCode, assembled using z88db-z80asm from <filename>.asm into object code <filename>.o and listing <filename>.lis. The <filename>.o file is loaded into zen80g simulator and executed.

# Screenshots
<img src="images/screen1.png" alt="zen80g Terminal Screen" width="700">

<img src="images/screen2.png" alt="zen80g Terminal Screen" width="700">

# Assembling sample programs
I'm still learning the capabilities of z88dk. The following command tries out a bunch of the output features. Since this simulator is not based on any real model, I use the `-b` option to declare a raw binary with no special header on the file.
`z88dk-z80asm -l -b -m -g -o=monitor.o monitor.asm fifoqueue.asm`

The -b option tells the assembler to generate plain binary output without any system headers used by specific simulators.
## Assembler command line options
```
% z88dk-z80asm -h

Z80 Macro Assembler 26608-d64554bf75-20261025
(c) InterLogic 1993-2009, Paulo Custodio 2011-2026

Usage:
  z80asm [options] { @<modulefile> | <filename> }

  [] = optional, {} = may be repeated, | = OR clause.

  To assemble 'fred.asm' use 'fred' or 'fred.asm'

  <modulefile> contains list of file names of all modules to be linked,
  one module per line.

  File types recognized or created by z80asm:
    .asm   = source file
    .o     = object file
    .lis   = list file
    .bin   = Z80 binary file
    .sym   = symbols file
    .map   = map file
    .reloc = reloc file
    .def   = global address definition file

Help Options:
  -h                    Show help options
  -v                    Be verbose

Preprocessor Options:
  -IXIY                 Swap IX and IY registers
  -I[=]DIR              Add directory to include search path
  -D[=]SYMBOL[=VALUE]   Define a static symbol in decimal or hex
  -ucase                Convert identifiers to upper case
  -raw-strings          Double-quoted strings may include any character
                        except double quotes
  -m4[=]OPTIONS         Pass options to the m4 subprocess

Code Generation Options:
  -m[=]CPU              Assemble for the specified CPU, default z80, one of:
                        *, 8080, 8080_strict, 8085, 8085_strict, 
                        ez80, ez80_strict, ez80_z80, ez80_z80_strict, 
                        gbz80, gbz80_strict, 
                        kc160, kc160_strict, kc160_z80, kc160_z80_strict, 
                        r2ka, r2ka_strict, r3k, r3k_strict, r4k, r4k_strict, 
                        r5k, r5k_strict, r6k, r6k_strict, 
                        r800, r800_strict, 
                        vm1, vm1_strict, 
                        z180, z180_strict, z80, z80_strict, z80n, z80n_strict
  -no-synth             Do not assemble synthetic opcodes
  -float[=]FORMAT       Set default float format, one of:
                        genmath, math48, ieee16, ieee32, ieee64,
                        z80, zx81, zx, z88, mbfs, mbf40, mbf64, am9511
  -opt-speed            Optimize for speed
  -debug                Add debug info to map file

Libraries:
  -L[=]DIR              Add directory to library search path
  -x[=]FILE[.lib]       Create a library file.lib
  -l[=]FILE[.lib]       Use library file.lib

Binary Output:
  -O[=]DIR              Output directory
  -o[=]FILE             Output binary file
  -b                    Assemble and link/relocate to file.bin
  -split-bin            Create one binary file per section
  -d                    Assemble only updated files
  -R                    Create relocatable code
  -reloc-info           Generate binary file relocation information
  -r[=]ADDR             Relocate binary file to given address in decimal or hex
  -f[=]BYTE             Default value to fill in DEFS in decimal or hex

Output File Options:
  -s                    Create symbol table file.sym
  -l                    Create listing file.lis
  -m                    Create address map file.map
  -g                    Create global definition file.def

Appmake Options:
  +zx81                 Generate ZX81 .P file, origin at 16514
  +zx                   Generate ZX Spectrum .tap file, origin defaults to
                        23760 (in a REM), but can be set with -rORG >= 24000
                        for above RAMTOP
```
# Running sample programs
`zen80g -program monitor.o`

# Adding simulated devices to the zen80g virtual machine
The zen80 simulator used by the zen80g virtual computer handles the simulation of interrupts from the host. When a real device interrupts the host, the host notifies zen80 simulator by setting the cpu.INT boolean true and providing the low byte vector for the interrupt service routing. On each execution cycle, zen80 checks the interrupt flag. If true, it activates the interrupt service, collects the cpu.I and the Mode 2 vector (low byte of service routine) from the interruptSources in the InerruptController
struct. These struct must be set up on initialization of the zen80g virtual machine. The InterruptController gives lowest priority to the built-in terminal source.

```
type InterruptController struct {
	*zen80io.MappedIO
	mu                     sync.RWMutex
	interruptVector        uint8
	mode0Instruction       []uint8
	terminalInput          []byte
	terminalInputPort      uint16
	terminalOutputPort     uint16
	terminalOutputHandler  func(uint8)
	interruptSources       []*InterruptSource
	interruptSourcesByName map[string]*InterruptSource
	terminalInterrupt      *InterruptSource
}

// InterruptSource represents one device's interrupt request and Mode 2 vector.
// Device sources are checked in registration order; the terminal source has
// lower priority than registered device sources.
type InterruptSource struct {
	controller *InterruptController
	name       string
	vector     uint8
	pending    bool
}
```

To initialize the cpu, the zen80g program populates an array of InterruptSource, one for each simulated device, and then calls NewInterruptController with the address of the array.

When a real device interrupt the host. The host activates the zen80 interrupt by setting cpu.INT true and supplying the name of the interrupting source which the simulator uses to find the vector to generate the low byte of the interruot service routine in the interrupt vector table in simulated memory.

When an interrupt occurs, the program calls GetInterruptVector(). GetInterruptVector searchs through the InterruptSources array in priority order for a source with .pending set true. The first one found is returned and used to pass to the z80 cou as the interrupt low byte vector.

The host program uses these functions to generate an interrupt to the zen80 simulator:
```
// Request asserts this source's interrupt until Clear is called.
func (s *InterruptSource) Request() {
	s.controller.mu.Lock()
	s.pending = true
	s.controller.mu.Unlock()
}

// Clear deasserts this source's interrupt request.
func (s *InterruptSource) Clear() {
	s.controller.mu.Lock()
	s.pending = false
	s.controller.mu.Unlock()
}

// IsPending reports whether this source is currently requesting an interrupt.
func (s *InterruptSource) IsPending() bool {
	s.controller.mu.RLock()
	defer s.controller.mu.RUnlock()
	return s.pending
}

// HasPendingInterrupt reports whether any registered device is requesting an interrupt.
func (c *InterruptController) HasPendingInterrupt() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	for _, source := range c.interruptSources {
		if source.pending {
			return true
		}
	}
	return false
}
```
The host program is responsible for clearing the interrupt once it is serviced so that other devices have a chance to
assert interrupts.

## Example for an 8-switch input
The SwitchBlock provides 8 bits of input on port 3. The terminal/keyboard uses port 1:
```
switchBlock := devices.GetSwitchBlock()
controller.RegisterReadHandler(0x03, func(_ uint16) uint8 {
    state, err := switchBlock.Read()
    if err != nil {
        log.Printf("Failed to read switches: %v", err)
    }
    return state
})
```
Z80 IN operations on port 3 read the switch value.

The interrupt part is not automatic: the controller currently maps I/O ports, but it doesn’t register or aggregate interrupt sources. For a standalone SwitchBlock, its interrupt event must request the interrupt by calling Request(), and SetMode2Handler must point the selected vector to an interrupt handler that reads or acknowledges the SwitchBlock.

If the terminal and SwitchBlock need to interrupt at the same time, there’s an important limitation: the controller stores a single interrupt vector, and the terminal-specific updater in buttonfunctions.go can clear cpu.INT when terminal input drains. Supporting multiple interrupting devices cleanly would require a shared interrupt-request/acknowledgment mechanism and a handler that identifies the pending source.

Implemented multi-device interrupt support. Devices now register an InterruptSource with its own Mode 2 vector, then call 
Request() when they need service and Clear() when acknowledged. The controller selects the highest-priority pending source: registered devices are prioritized in registration order, ahead of the built-in terminal source. The CPU’s INT line now reflects whether any source is pending.

For a SwitchBlock on port 3, the setup looks like:
```
switchIRQ, err := controller.RegisterInterruptSource("switches", 0x02)
if err != nil {
    return err
}

controller.RegisterReadHandler(0x03, func(uint16) uint8 {
    state, err := switchBlock.Read()
    if err != nil {
        log.Printf("Failed to read switches: %v", err)
    }
    return state
})

if err := controller.InstallMode2Handler(mem, cpu.I, 0x02, switchHandlerAddress); err != nil {
    return err
}

// On a switch event:
switchIRQ.Request()

// In the switch interrupt handler, after servicing the device:
switchIRQ.Clear()
```
A Z80 program would use the IN(3) op code to read the byte from the switch block.

The registration and per-source vector APIs are in interruptcontroller.go; the UI now synchronizes the CPU line from all pending sources in buttonfunctions.go.

**Each device must still request and clear its own interrupt; the controller doesn’t infer interrupts from port reads.**

The physical I2C LEDBlock status is readable from port `0x02`, LED state changes request interrupts to vector 0x06.