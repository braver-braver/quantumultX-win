package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPipeLifecycle(t *testing.T) {
	binary := os.Getenv("SING_BOX")
	if binary == "" {
		t.Skip("set SING_BOX")
	}
	// Avoid connecting to a real user's running controller.
	owner := fmt.Sprintf("S-1-5-21-123456-654321-123456-%d", os.Getpid())
	l, err := listen(owner)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	c := controller{
		m:       manager{binary: binary, dir: t.TempDir(), log: io.Discard},
		profile: []byte("{}"),
	}
	done := make(chan error, 1)
	go func() { done <- c.serve(ctx, l) }()
	defer func() {
		cancel()
		select {
		case err := <-done:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(5 * time.Second):
			t.Error("listener did not shut down")
		}
	}()
	request := func(op, state string) int {
		t.Helper()
		out, err := query(ctx, owner, op)
		if err != nil || out.State != state || out.Error != "" {
			t.Fatalf("%s: %+v, %v", op, out, err)
		}
		return out.PID
	}
	request("status", "stopped")
	pid := request("start", "running")
	if pid <= 0 || request("start", "running") != pid || request("status", "running") != pid {
		t.Fatal("duplicate start changed PID")
	}
	request("stop", "stopped")
	request("stop", "stopped")
	request("start", "running")
}

func TestControlRejectsInput(t *testing.T) {
	if l, err := listen("not-a-sid"); err == nil {
		l.Close()
		t.Fatal("invalid SID accepted")
	}
	c := controller{m: manager{binary: filepath.Join(t.TempDir(), "missing.exe"), log: io.Discard}}
	for _, op := range []string{"", "start --config x", "run", "start\nstop"} {
		if r := c.handle(t.Context(), op); r.Error == "" || r.State != "stopped" {
			t.Fatalf("accepted %q: %+v", op, r)
		}
	}
	if r := c.handle(t.Context(), "start"); r.State != "failed" || r.Error == "" {
		t.Fatalf("expected start failure: %+v", r)
	}
	if r := c.handle(t.Context(), "stop"); r.State != "stopped" {
		t.Fatalf("stop did not clear failure: %+v", r)
	}
}
