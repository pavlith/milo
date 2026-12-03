//go:build !linux || android

package main

import "github.com/pavlith/milo/extensions/mail/backend"

func platformCredentials() backend.CredentialStore { return nil }
