//go:build linux && !android

package main

import (
	"context"

	"github.com/godbus/dbus/v5"
	"github.com/pavlith/milo/extensions/mail/backend"
)

const (
	secretBus  = "org.freedesktop.secrets"
	secretPath = "/org/freedesktop/secrets"
	service    = "org.freedesktop.Secret.Service"
	item       = "org.freedesktop.Secret.Item"
)

type secretService struct{}

type secretValue struct {
	Session     dbus.ObjectPath
	Parameters  []byte
	Value       []byte
	ContentType string
}

func platformCredentials() backend.CredentialStore { return secretService{} }

func (secretService) Available(ctx context.Context) bool {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return false
	}
	defer conn.Close()
	var collection dbus.ObjectPath
	err = conn.Object(secretBus, secretPath).CallWithContext(ctx, service+".ReadAlias", 0, "default").Store(&collection)
	if err != nil || collection == "/" {
		return false
	}
	var locked dbus.Variant
	err = conn.Object(secretBus, collection).CallWithContext(ctx, "org.freedesktop.DBus.Properties.Get", 0,
		"org.freedesktop.Secret.Collection", "Locked").Store(&locked)
	value, ok := locked.Value().(bool)
	return err == nil && ok && !value
}

func (secretService) Get(ctx context.Context, id string) ([]byte, error) {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return nil, backend.ErrCredentialUnavailable
	}
	defer conn.Close()
	path, err := findSecret(ctx, conn, id)
	if err != nil || path == "" {
		return nil, backend.ErrCredentialUnavailable
	}
	session, err := openSecretSession(ctx, conn)
	if err != nil {
		return nil, backend.ErrCredentialUnavailable
	}
	var secret secretValue
	if err := conn.Object(secretBus, path).CallWithContext(ctx, item+".GetSecret", 0, session).Store(&secret); err != nil {
		return nil, backend.ErrCredentialUnavailable
	}
	return secret.Value, nil
}

func (secretService) Set(ctx context.Context, id string, value []byte) error {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return backend.ErrCredentialUnavailable
	}
	defer conn.Close()
	path, err := findSecret(ctx, conn, id)
	if err != nil {
		return err
	}
	session, err := openSecretSession(ctx, conn)
	if err != nil {
		return backend.ErrCredentialUnavailable
	}
	secret := secretValue{Session: session, Parameters: []byte{}, Value: value, ContentType: "text/plain; charset=utf-8"}
	if path != "" {
		if err := conn.Object(secretBus, path).CallWithContext(ctx, item+".SetSecret", 0, secret).Err; err != nil {
			return backend.ErrCredentialUnavailable
		}
		return nil
	}
	var collection dbus.ObjectPath
	if err := conn.Object(secretBus, secretPath).CallWithContext(ctx, service+".ReadAlias", 0, "default").Store(&collection); err != nil || collection == "/" {
		return backend.ErrCredentialUnavailable
	}
	properties := map[string]dbus.Variant{
		item + ".Label":      dbus.MakeVariant("Milo Mail IMAP password"),
		item + ".Attributes": dbus.MakeVariant(secretAttributes(id)),
	}
	var prompt dbus.ObjectPath
	if err := conn.Object(secretBus, collection).CallWithContext(ctx, "org.freedesktop.Secret.Collection.CreateItem", 0,
		properties, secret, true).Store(&path, &prompt); err != nil || path == "/" || prompt != "/" {
		return backend.ErrCredentialUnavailable
	}
	return nil
}

func (secretService) Delete(ctx context.Context, id string) error {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return backend.ErrCredentialUnavailable
	}
	defer conn.Close()
	path, err := findSecret(ctx, conn, id)
	if err != nil || path == "" {
		return err
	}
	var prompt dbus.ObjectPath
	if err := conn.Object(secretBus, path).CallWithContext(ctx, item+".Delete", 0).Store(&prompt); err != nil || prompt != "/" {
		return backend.ErrCredentialUnavailable
	}
	return nil
}

func findSecret(ctx context.Context, conn *dbus.Conn, id string) (dbus.ObjectPath, error) {
	var unlocked, locked []dbus.ObjectPath
	if err := conn.Object(secretBus, secretPath).CallWithContext(ctx, service+".SearchItems", 0, secretAttributes(id)).Store(&unlocked, &locked); err != nil || len(locked) != 0 {
		return "", backend.ErrCredentialUnavailable
	}
	if len(unlocked) == 1 {
		return unlocked[0], nil
	}
	if len(unlocked) > 1 {
		return "", backend.ErrCredentialUnavailable
	}
	return "", nil
}

func secretAttributes(id string) map[string]string {
	return map[string]string{"service": backend.ID, "account": id}
}

func openSecretSession(ctx context.Context, conn *dbus.Conn) (dbus.ObjectPath, error) {
	var output dbus.Variant
	var path dbus.ObjectPath
	err := conn.Object(secretBus, secretPath).CallWithContext(ctx, service+".OpenSession", 0, "plain", dbus.MakeVariant("")).Store(&output, &path)
	return path, err
}
