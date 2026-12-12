package main

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestValidate(t *testing.T) {
	binary := os.Getenv("SING_BOX")
	if binary == "" {
		t.Skip("set SING_BOX to the absolute path of sing-box")
	}
	m := manager{binary: binary, dir: t.TempDir(), log: io.Discard}
	for _, tc := range []struct {
		name, profile string
		valid         bool
	}{
		{"minimal", "{}", true},
		{"malformed", "{", false},
		{"unknown outbound", `{"outbounds":[{"type":"unknown-outbound"}]}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := m.validate(t.Context(), []byte(tc.profile))
			if (err == nil) != tc.valid {
				t.Fatalf("validate returned %v, want valid=%v", err, tc.valid)
			}
		})
	}
}

func TestMissingCore(t *testing.T) {
	dir := t.TempDir()
	m := manager{binary: filepath.Join(dir, "missing.exe"), dir: dir, log: io.Discard}
	if m.validate(t.Context(), nil) == nil {
		t.Fatal("missing executable passed validation")
	}
	if m.session(t.Context(), nil, "") == nil {
		t.Fatal("missing executable started")
	}
}

func TestSession(t *testing.T) {
	binary := os.Getenv("SING_BOX")
	if binary == "" {
		t.Skip("set SING_BOX")
	}
	for _, name := range []string{"cancel", "invalid profile at runtime", "UI cannot start"} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			m := manager{binary: binary, dir: dir, log: io.Discard}
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			profile, app := "{}", ""
			switch name {
			case "cancel":
				timer := time.AfterFunc(500*time.Millisecond, cancel)
				defer timer.Stop()
			case "invalid profile at runtime":
				profile = "{"
			case "UI cannot start":
				app = filepath.Join(dir, "missing.exe")
			}
			err := m.session(ctx, []byte(profile), app)
			if ctx.Err() == context.DeadlineExceeded {
				t.Fatal("session failed to terminate")
			}
			if (err == nil) != (name == "cancel") {
				t.Fatalf("unexpected result: %v", err)
			}
		})
	}
}
