package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"

	"golang.org/x/sys/windows/svc"
)

type host struct {
	binary, config, fallback, owner string
}

func platformCommand(args []string) error {
	switch args[0] {
	case "ctl":
		if len(args) != 2 {
			return errors.New("usage: singdesk-core ctl status|start|stop")
		}
		sid, err := currentSID()
		if err != nil {
			return err
		}
		out, err := query(context.Background(), sid, args[1])
		if err != nil {
			return err
		}
		if err := json.NewEncoder(os.Stdout).Encode(out); err != nil {
			return err
		}
		if out.Error != "" {
			return errors.New(out.Error)
		}
		return nil
	case "serve", "service":
	default:
		return errors.New("expected serve, service or ctl")
	}

	var h host
	flags := flag.NewFlagSet(args[0], flag.ContinueOnError)
	flags.StringVar(&h.binary, "core", "", "trusted sing-box executable")
	flags.StringVar(&h.config, "config", "", "trusted profile")
	flags.StringVar(&h.fallback, "fallback", "", "optional backup profile")
	if args[0] == "service" {
		flags.StringVar(&h.owner, "owner-sid", "", "Windows user SID controlling this service")
	}
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}
	if flags.NArg() != 0 || h.binary == "" || h.config == "" {
		return errors.New("specify -core and -config")
	}
	if args[0] == "service" {
		if h.owner == "" || !filepath.IsAbs(h.binary) || !filepath.IsAbs(h.config) ||
			(h.fallback != "" && !filepath.IsAbs(h.fallback)) {
			return errors.New("service requires -owner-sid and absolute paths")
		}
		return svc.Run("SingDeskCore", h)
	}
	sid, err := currentSID()
	if err != nil {
		return err
	}
	h.owner = sid
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	return h.run(ctx, nil, os.Stderr)
}

func (h host) run(ctx context.Context, ready chan<- struct{}, log io.Writer) error {
	if err := protectSession(); err != nil {
		return err
	}
	binary, err := filepath.Abs(h.binary)
	if err != nil {
		return err
	}
	m := manager{binary: binary, log: log}
	data, err := m.profile(ctx, h.config, h.fallback)
	if err != nil {
		return err
	}
	l, err := listen(h.owner)
	if err != nil {
		return fmt.Errorf("open control pipe: %w", err)
	}
	if ready != nil {
		close(ready)
	}
	c := controller{m: m, profile: data}
	return c.serve(ctx, l)
}

func (h host) Execute(_ []string, requests <-chan svc.ChangeRequest, status chan<- svc.Status) (bool, uint32) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	state := svc.Status{State: svc.StartPending, WaitHint: 40000}
	status <- state
	ready := make(chan struct{})
	done := make(chan error, 1)
	go func() { done <- h.run(ctx, ready, io.Discard) }()
	for {
		select {
		case <-ready:
			ready = nil
			state = svc.Status{State: svc.Running, Accepts: svc.AcceptStop | svc.AcceptShutdown}
			status <- state
		case req, ok := <-requests:
			if !ok || req.Cmd == svc.Stop || req.Cmd == svc.Shutdown {
				status <- svc.Status{State: svc.StopPending, WaitHint: 10000}
				cancel()
				<-done
				return false, 0
			}
			if req.Cmd == svc.Interrogate {
				status <- state
			}
		case err := <-done:
			if err != nil {
				return true, 1
			}
			return false, 0
		}
	}
}
