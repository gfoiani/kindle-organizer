package watch

import (
	"strings"
	"testing"
)

// Lines lipc-wait-event -m printed on a KT5 (FW 5.18.3) for two plug/unplug
// cycles, from diagnostic v4.
func TestParseEventReadsTheLinesTheKindlePrints(t *testing.T) {
	cases := []struct {
		line string
		want Event
	}{
		{"userstoreUnAvailable ", PluggedIn},
		{"userstoreAvailable ", Unplugged},
		{"userstoreAvailable", Unplugged},
		{"userstoreIsLikelyToUnMount ", NoEvent},
		{"userstoreNotUnMountingNevermind ", NoEvent},
		{"driveModeStateChanged 0", NoEvent},
		{`usbUnconfigured "safe"`, NoEvent},
		{"", NoEvent},
	}
	for _, c := range cases {
		if got := ParseEvent(c.line); got != c.want {
			t.Errorf("ParseEvent(%q) = %v, want %v", c.line, got, c.want)
		}
	}
}

func TestTheEventsWaitedForAreTheOnesTheKindleSends(t *testing.T) {
	// usbPlugIn/usbPlugOut never came on the device: a wait on them only ever timed out.
	if EventSource != "com.lab126.volumd" {
		t.Errorf("EventSource = %q", EventSource)
	}
	for _, name := range EventNames {
		if ParseEvent(name+" ") == NoEvent {
			t.Errorf("%q is waited for but means nothing to the loop", name)
		}
	}
	if len(EventNames) != 2 {
		t.Errorf("EventNames = %v, want the plug-in and the unplug", EventNames)
	}
}

func TestFirstEventSkipsLinesThatSayNothingAboutTheCable(t *testing.T) {
	out := strings.NewReader("userstoreIsLikelyToUnMount \nuserstoreUnAvailable \nuserstoreAvailable \n")

	event, err := FirstEvent(out)

	if err != nil || event != PluggedIn {
		t.Errorf("FirstEvent = %v, %v; want PluggedIn", event, err)
	}
}

func TestFirstEventIsNoEventWhenTheOutputEnds(t *testing.T) {
	event, err := FirstEvent(strings.NewReader("driveModeStateChanged 1\n"))

	if err != nil || event != NoEvent {
		t.Errorf("FirstEvent = %v, %v; want NoEvent, nil", event, err)
	}
}
