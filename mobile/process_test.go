package mobile

import (
	"sync/atomic"
	"testing"
)

func TestProcessDoesNotReinitializeForReplacementActivity(t *testing.T) {
	var p Process
	var started atomic.Int32
	entered, finish, done := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	go func() {
		done <- p.Run(func() error {
			started.Add(1)
			close(entered)
			<-finish
			return nil
		})
	}()
	<-entered
	restart := func() error { started.Add(1); return nil }
	if err := p.Run(restart); err != nil {
		t.Error(err)
	}
	close(finish)
	if err := <-done; err != nil {
		t.Error(err)
	}
	if err := p.Run(restart); err != nil || started.Load() != 1 {
		t.Fatalf("started %d graphs: %v", started.Load(), err)
	}
}
