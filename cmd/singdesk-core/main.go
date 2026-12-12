package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"time"
)

func main() {
	if err := run(); err != nil {
		slog.Error("core manager", "error", err)
		os.Exit(1)
	}
}

func run() error {
	binary := flag.String("core", "", "path to sing-box.exe")
	file := flag.String("config", "", "path to a trusted sing-box JSON profile")
	check := flag.Bool("check", false, "validate without starting the core")
	ui := flag.String("ui", "", "optional path to SingDesk.exe for a shared session")
	flag.Parse()
	if *binary == "" || *file == "" || flag.NArg() != 0 {
		return errors.New("usage: singdesk-core -core <exe> -config <json> [-check] [-ui <exe>]")
	}
	path, err := filepath.Abs(*binary)
	if err != nil {
		return fmt.Errorf("resolve core: %w", err)
	}
	config, err := filepath.Abs(*file)
	if err != nil {
		return fmt.Errorf("resolve profile: %w", err)
	}
	data, err := os.ReadFile(config)
	if err != nil {
		return fmt.Errorf("read profile: %w", err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	m := manager{binary: path, dir: filepath.Dir(config), log: os.Stderr}
	if err := m.validate(ctx, data); err != nil {
		return err
	}
	if *check {
		slog.Info("profile validated")
		return nil
	}
	if *ui != "" {
		app, err := filepath.Abs(*ui)
		if err != nil {
			return fmt.Errorf("resolve UI: %w", err)
		}
		return m.session(ctx, data, app)
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	// A desktop parent can close its input pipe to end the session.
	go func() {
		_, _ = io.Copy(io.Discard, os.Stdin)
		cancel()
	}()
	return m.session(ctx, data, "")
}

type manager struct {
	binary, dir string
	log         io.Writer
}

// Feed the same snapshot to both commands. Editing the source file during
// validation cannot replace the profile between check and run.
func (m manager) command(ctx context.Context, action string, data []byte) *exec.Cmd {
	cmd := exec.CommandContext(ctx, m.binary, action, "-c", "stdin", "--disable-color")
	cmd.Dir = m.dir
	cmd.Stdin = bytes.NewReader(data)
	cmd.Stdout = m.log
	cmd.Stderr = m.log
	cmd.WaitDelay = 3 * time.Second
	return cmd
}

func (m manager) validate(ctx context.Context, data []byte) error {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	err := m.command(ctx, "check", data).Run()
	if ctx.Err() != nil {
		return fmt.Errorf("validate profile: %w", ctx.Err())
	}
	if err != nil {
		return fmt.Errorf("validate profile: %w", err)
	}
	return nil
}

func (m manager) session(ctx context.Context, data []byte, app string) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	core := m.command(ctx, "run", data)
	if err := core.Start(); err != nil {
		return fmt.Errorf("start core: %w", err)
	}
	slog.Info("core process started", "pid", core.Process.Pid)
	coreDone := wait(core)
	var uiDone <-chan error
	if app != "" {
		ui := exec.CommandContext(ctx, app)
		ui.Dir = filepath.Dir(app)
		if err := ui.Start(); err != nil {
			cancel()
			<-coreDone
			return fmt.Errorf("start UI: %w", err)
		}
		uiDone = wait(ui)
	}
	select {
	case err := <-coreDone:
		requested := ctx.Err() != nil
		cancel()
		if uiDone != nil {
			<-uiDone
		}
		if !requested {
			if err != nil {
				return fmt.Errorf("unexpected core exit: %w", err)
			}
			return errors.New("core exited without a stop request")
		}
	case err := <-uiDone:
		requested := ctx.Err() != nil
		cancel()
		<-coreDone
		if !requested && err != nil {
			return fmt.Errorf("UI exited: %w", err)
		}
	}
	slog.Info("core stopped")
	return nil
}

func wait(cmd *exec.Cmd) <-chan error {
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	return done
}
