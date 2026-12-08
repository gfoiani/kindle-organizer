package watch

import (
	"bufio"
	"io"
	"strings"
)

// Event is what a wait on the firmware's events reports about the cable.
type Event int

const (
	// NoEvent: the wait timed out, or the line says nothing about the cable.
	NoEvent Event = iota
	// PluggedIn: /mnt/us has gone to the computer.
	PluggedIn
	// Unplugged: /mnt/us is the device's again (driveModeState is back to 0).
	Unplugged
)

// EventSource and EventNames are what a KT5 on FW 5.18.3 sent for every
// plug-in and unplug (diagnostic v4). Its com.lab126.hal never sent the
// usbPlugIn/usbPlugOut a wait used to name; volumd's userstore events bracket
// the USB export, and userstoreAvailable comes after driveModeState is 0.
const EventSource = "com.lab126.volumd"

var EventNames = []string{"userstoreUnAvailable", "userstoreAvailable"}

// ParseEvent reads one line of `lipc-wait-event -m`: the event name, then
// its arguments, if any.
func ParseEvent(line string) Event {
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return NoEvent
	}
	switch fields[0] {
	case "userstoreUnAvailable":
		return PluggedIn
	case "userstoreAvailable":
		return Unplugged
	default:
		return NoEvent
	}
}

// FirstEvent reads lines until one is about the cable; NoEvent when the
// output ends first.
func FirstEvent(r io.Reader) (Event, error) {
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		if event := ParseEvent(scanner.Text()); event != NoEvent {
			return event, nil
		}
	}
	return NoEvent, scanner.Err()
}
