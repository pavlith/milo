package extensions

import (
	"context"
	"os"
	"os/exec"
	"syscall"
	"time"

	"github.com/pavlith/milo/sdk/go/protocol"
)

type process struct {
	peer  *protocol.Peer
	done  chan struct{}
	kill  func()
	stdin *os.File
}

func startProcess(executable, directory string, handler protocol.Handler) (*process, error) {
	outRead, outWrite, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	defer outWrite.Close()
	inRead, inWrite, err := os.Pipe()
	if err != nil {
		outRead.Close()
		return nil, err
	}
	defer inRead.Close()
	cmd := exec.Command(executable)
	cmd.Dir = directory
	cmd.Stdin, cmd.Stdout = inRead, outWrite
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true, Pdeathsig: syscall.SIGKILL}
	if err := cmd.Start(); err != nil {
		outRead.Close()
		inWrite.Close()
		return nil, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	p := &process{peer: protocol.NewPeer(ctx, outRead, inWrite, handler), done: make(chan struct{}), stdin: inWrite}
	p.kill = func() { _ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	go func() {
		_ = cmd.Wait()
		p.kill()
		cancel()
		outRead.Close()
		inWrite.Close()
		close(p.done)
	}()
	go func() {
		select {
		case <-p.done:
		case <-p.peer.Done():
			p.kill()
		}
	}()
	return p, nil
}

func (p *process) stop(ctx context.Context) {
	grace, cancel := context.WithTimeout(ctx, 600*time.Millisecond)
	_ = p.peer.Call(grace, "extension/shutdown", nil, nil)
	cancel()
	_ = p.stdin.Close()
	select {
	case <-p.done:
		return
	case <-time.After(100 * time.Millisecond):
	case <-ctx.Done():
	}
	p.kill()
	select {
	case <-p.done:
	case <-ctx.Done():
	}
}
