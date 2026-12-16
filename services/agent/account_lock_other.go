//go:build !linux

package agent

import "context"

// Subscription authorization is initially supported by the Linux desktop.
func (s *accountStore) lock(context.Context) (func(), error) { return nil, errConfig }
