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
	"strings"
	"time"
)

func main() {
	if err := run(); err != nil {
		slog.Error("core manager", "error", err)
		os.Exit(1)
	}
}

func run() error {
	if len(os.Args) > 1 && !strings.HasPrefix(os.Args[1], "-") {
		return platformCommand(os.Args[1:])
	}
	binary := flag.String("core", "", "path to sing-box.exe")
	file := flag.String("config", "", "path to a trusted sing-box JSON profile")
	fallback := flag.String("fallback", "", "trusted backup profile for validation failures only")
	check := flag.Bool("check", false, "validate without starting the core")
	ui := flag.String("ui", "", "optional path to SingDesk.exe for a shared session")
	flag.Parse()
	if *binary == "" || *file == "" || flag.NArg() != 0 || (*check && *fallback != "") {
		return errors.New("usage: singdesk-core -core <exe> -config <json> [-check | -fallback <json>] [-ui <exe>]")
	}
	path, err := filepath.Abs(*binary)
	if err != nil {
		return fmt.Errorf("resolve core: %w", err)
	}
	if err := protectSession(); err != nil {
		return fmt.Errorf("protect core session: %w", err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	m := manager{binary: path, log: os.Stderr}
	data, err := m.profile(ctx, *file, *fallback)
	if err != nil {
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

func (m *manager) profile(ctx context.Context, file, fallback string) ([]byte, error) {
	path, err := filepath.Abs(file)
	if err != nil {
		return nil, fmt.Errorf("resolve profile: %w", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read profile: %w", err)
	}
	m.dir = filepath.Dir(path)
	if err := m.validate(ctx, data); err != nil {
		var rejected *exec.ExitError
		if fallback == "" || !errors.As(err, &rejected) || ctx.Err() != nil {
			return nil, err
		}
		slog.Warn("profile rejected; checking explicit fallback")
		return m.profile(ctx, fallback, "")
	}
	return data, nil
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
