//go:build !linux || android

package backend

import "context"

type unavailableCredentials struct{}

func cardDAVCredentials() cardDAVCredentialStore                                 { return unavailableCredentials{} }
func (unavailableCredentials) Get(context.Context, string) ([]byte, error) { return nil, errCardDAVKeyring }
func (unavailableCredentials) Set(context.Context, string, []byte) error   { return errCardDAVKeyring }
func (unavailableCredentials) Delete(context.Context, string) error        { return errCardDAVKeyring }
