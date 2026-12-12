package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os/exec"
	"time"

	"github.com/Microsoft/go-winio"
	"golang.org/x/sys/windows"
)

const pipePrefix = `\\.\pipe\SingDesk.Core.v1.`

type reply struct {
	State string `json:"state"`
	PID   int    `json:"pid,omitempty"`
	Error string `json:"error,omitempty"`
}

// The server serializes operations. Clients cannot supply executable paths,
// arguments or profile contents. Each start uses the same validated snapshot.
type controller struct {
	m       manager
	profile []byte
	cmd     *exec.Cmd
	done    <-chan error
	cancel  context.CancelFunc
	failed  bool
}

func (c *controller) clear() {
	c.cancel()
	c.cmd, c.done, c.cancel = nil, nil, nil
}

func (c *controller) stop() {
	if c.done != nil {
		c.cancel()
		<-c.done
		c.clear()
	}
	c.failed = false
}

func (c *controller) handle(ctx context.Context, op string) reply {
	select {
	case err := <-c.done:
		c.clear()
		c.failed = true
		slog.Error("core exited unexpectedly", "error", err)
	default:
	}

	out := reply{State: "stopped"}
	switch op {
	case "start":
		if c.cmd == nil {
			child, cancel := context.WithCancel(ctx)
			cmd := c.m.command(child, "run", c.profile)
			if err := cmd.Start(); err != nil {
				cancel()
				slog.Error("start core", "error", err)
				c.failed = true
				out.Error = "start failed"
			} else {
				c.cmd, c.done, c.cancel = cmd, wait(cmd), cancel
				c.failed = false
			}
		}
	case "stop":
		c.stop()
	case "status":
	default:
		out.Error = "invalid operation"
	}
	if c.cmd != nil {
		out.State, out.PID = "running", c.cmd.Process.Pid
	} else if c.failed {
		out.State = "failed"
	}
	return out
}

func currentSID() (string, error) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return "", err
	}
	return user.User.Sid.String(), nil
}

func listen(owner string) (net.Listener, error) {
	self, err := currentSID()
	if err != nil {
		return nil, err
	}
	sid, err := windows.StringToSid(owner)
	if err != nil || sid.String() != owner {
		return nil, errors.New("invalid owner SID")
	}
	// Data read/write, read attributes for CreateFile, and synchronize, excluding FILE_CREATE_PIPE_INSTANCE.
	acl := "D:P(A;;GA;;;" + self + ")"
	if self != owner {
		acl += "(A;;0x100083;;;" + owner + ")"
	}
	return winio.ListenPipe(pipePrefix+owner, &winio.PipeConfig{SecurityDescriptor: acl})
}

func (c *controller) serve(ctx context.Context, l net.Listener) error {
	defer c.stop()
	defer l.Close()
	stop := context.AfterFunc(ctx, func() { l.Close() })
	defer stop()
	for {
		conn, err := l.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("accept pipe: %w", err)
		}
		c.exchange(ctx, conn)
		conn.Close()
	}
}

func (c *controller) exchange(ctx context.Context, conn net.Conn) {
	if err := conn.SetDeadline(time.Now().Add(2 * time.Second)); err != nil {
		return
	}
	line, err := bufio.NewReader(io.LimitReader(conn, 16)).ReadString('\n')
	if err != nil || ctx.Err() != nil {
		return
	}
	result := c.handle(ctx, line[:len(line)-1])
	if err := json.NewEncoder(conn).Encode(result); err != nil {
		slog.Debug("reply failed", "error", err)
	}
}

func query(ctx context.Context, owner, op string) (reply, error) {
	if op != "status" && op != "start" && op != "stop" {
		return reply{}, errors.New("expected status, start or stop")
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	conn, err := winio.DialPipeAccess(ctx, pipePrefix+owner, windows.FILE_READ_DATA|windows.FILE_WRITE_DATA|windows.FILE_READ_ATTRIBUTES|windows.SYNCHRONIZE)
	if err != nil {
		return reply{}, fmt.Errorf("connect to SingDesk: %w", err)
	}
	defer conn.Close()
	deadline, _ := ctx.Deadline()
	if err := conn.SetDeadline(deadline); err != nil {
		return reply{}, err
	}
	if _, err := io.WriteString(conn, op+"\n"); err != nil {
		return reply{}, err
	}
	var out reply
	err = json.NewDecoder(io.LimitReader(conn, 1024)).Decode(&out)
	return out, err
}
