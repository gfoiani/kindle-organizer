package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/gfoiani/kindle-organizer/component/internal/watch"
)

// fakeLipcWaitEvent puts a lipc-wait-event on PATH that runs body, but only
// when called the way the device's output was recorded (-m, volumd, both names).
func fakeLipcWaitEvent(t *testing.T, body string) {
	t.Helper()
	bin := t.TempDir()
	script := "#!/bin/sh\n" +
		`[ "$*" = "-m com.lab126.volumd userstoreUnAvailable,userstoreAvailable" ] || { echo "args: $*" >&2; exit 64; }` + "\n" +
		body + "\n"
	if err := os.WriteFile(filepath.Join(bin, "lipc-wait-event"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func TestWaitForUSBEventStopsTheMultiEventWaitAtTheFirstCableEvent(t *testing.T) {
	// -m never exits by itself: the wait must end on the event, not on eventTimeout.
	fakeLipcWaitEvent(t, `printf 'userstoreIsLikelyToUnMount \nuserstoreAvailable \n'; exec sleep 60`)
	start := time.Now()

	event, err := waitForUSBEvent(context.Background())

	if err != nil || event != watch.Unplugged {
		t.Fatalf("waitForUSBEvent = %v, %v; want Unplugged", event, err)
	}
	if elapsed := time.Since(start); elapsed > 20*time.Second {
		t.Errorf("took %v: the -m wait was not stopped after the event", elapsed)
	}
}

func TestWaitForUSBEventReportsAToolThatEndsWithoutAnEvent(t *testing.T) {
	// The loop backs off on an error; a nil here would make it spin.
	fakeLipcWaitEvent(t, `exit 0`)

	event, err := waitForUSBEvent(context.Background())

	if err == nil || event != watch.NoEvent {
		t.Errorf("waitForUSBEvent = %v, %v; want NoEvent and an error", event, err)
	}
}

func TestWaitForUSBEventEndsQuietlyOnShutdown(t *testing.T) {
	fakeLipcWaitEvent(t, `exec sleep 60`)
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	event, err := waitForUSBEvent(ctx)

	if err != nil || event != watch.NoEvent {
		t.Errorf("waitForUSBEvent = %v, %v; want NoEvent, nil", event, err)
	}
}
