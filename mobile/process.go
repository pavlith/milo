package mobile

import "sync/atomic"

// Process runs the Go application once, including if Android re-enters it
// while replacing the Activity and WebView.
type Process struct {
	started atomic.Bool
}

func (p *Process) Run(start func() error) error {
	if !p.started.CompareAndSwap(false, true) {
		return nil
	}
	return start()
}
