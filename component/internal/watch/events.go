package watch

import "io"

type Event int

const (
	NoEvent Event = iota
	PluggedIn
	Unplugged
)

const EventSource = ""

var EventNames = []string{}

func ParseEvent(line string) Event { return NoEvent }

func FirstEvent(r io.Reader) (Event, error) { return NoEvent, nil }
