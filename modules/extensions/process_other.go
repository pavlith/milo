//go:build !linux || android

package extensions

import (
	"context"
	"errors"

	"github.com/pavlith/milo/sdk/go/protocol"
)

type process struct {
	peer *protocol.Peer
	done chan struct{}
}

func startProcess(string, string, protocol.Handler) (*process, error) {
	return nil, errors.New("extension subprocesses require Linux")
}

func (*process) stop(context.Context) {}
