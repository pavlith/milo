//go:build !linux || android

package backend

import "context"

type unavailableCredentials struct{}

func platformCredentials() credentialStore                                 { return unavailableCredentials{} }
func (unavailableCredentials) Get(context.Context, string) ([]byte, error) { return nil, errKeyring }
func (unavailableCredentials) Set(context.Context, string, []byte) error   { return errKeyring }
func (unavailableCredentials) Delete(context.Context, string) error        { return errKeyring }
