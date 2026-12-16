//go:build linux && !android

package backend

import (
	"context"

	"github.com/godbus/dbus/v5"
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

func cardDAVCredentials() cardDAVCredentialStore { return secretService{} }

func (secretService) Get(ctx context.Context, id string) ([]byte, error) {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return nil, errCardDAVKeyring
	}
	defer conn.Close()
	path, err := findSecret(ctx, conn, id)
	if err != nil {
		return nil, err
	}
	if path == "" {
		return nil, errCardDAVKeyring
	}
	session, err := openSecretSession(ctx, conn)
	if err != nil {
		return nil, errCardDAVKeyring
	}
	var secret secretValue
	if err := conn.Object(secretBus, path).CallWithContext(ctx, item+".GetSecret", 0, session).Store(&secret); err != nil {
		return nil, errCardDAVKeyring
	}
	return secret.Value, nil
}

func (secretService) Set(ctx context.Context, id string, value []byte) error {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return errCardDAVKeyring
	}
	defer conn.Close()
	path, err := findSecret(ctx, conn, id)
	if err != nil {
		return err
	}
	session, err := openSecretSession(ctx, conn)
	if err != nil {
		return errCardDAVKeyring
	}
	secret := secretValue{Session: session, Parameters: []byte{}, Value: value, ContentType: "text/plain; charset=utf-8"}
	if path != "" {
		if err := conn.Object(secretBus, path).CallWithContext(ctx, item+".SetSecret", 0, secret).Err; err != nil {
			return errCardDAVKeyring
		}
		return nil
	}
	var collection dbus.ObjectPath
	if err := conn.Object(secretBus, secretPath).CallWithContext(ctx, service+".ReadAlias", 0, "default").Store(&collection); err != nil || collection == "/" {
		return errCardDAVKeyring
	}
	properties := map[string]dbus.Variant{
		item + ".Label":      dbus.MakeVariant("Milo Contacts CardDAV"),
		item + ".Attributes": dbus.MakeVariant(secretAttributes(id)),
	}
	var prompt dbus.ObjectPath
	if err := conn.Object(secretBus, collection).CallWithContext(ctx, "org.freedesktop.Secret.Collection.CreateItem", 0,
		properties, secret, true).Store(&path, &prompt); err != nil || path == "/" || prompt != "/" {
		return errCardDAVKeyring
	}
	return nil
}

func (secretService) Delete(ctx context.Context, id string) error {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return errCardDAVKeyring
	}
	defer conn.Close()
	path, err := findSecret(ctx, conn, id)
	if err != nil || path == "" {
		return err
	}
	var prompt dbus.ObjectPath
	if err := conn.Object(secretBus, path).CallWithContext(ctx, item+".Delete", 0).Store(&prompt); err != nil || prompt != "/" {
		return errCardDAVKeyring
	}
	return nil
}

func findSecret(ctx context.Context, conn *dbus.Conn, id string) (dbus.ObjectPath, error) {
	var unlocked, locked []dbus.ObjectPath
	if err := conn.Object(secretBus, secretPath).CallWithContext(ctx, service+".SearchItems", 0, secretAttributes(id)).Store(&unlocked, &locked); err != nil || len(locked) != 0 {
		return "", errCardDAVKeyring
	}
	if len(unlocked) == 1 {
		return unlocked[0], nil
	}
	if len(unlocked) > 1 {
		return "", errCardDAVKeyring
	}
	return "", nil
}

func secretAttributes(id string) map[string]string {
	return map[string]string{"service": ID, "account": id}
}

func openSecretSession(ctx context.Context, conn *dbus.Conn) (dbus.ObjectPath, error) {
	var output dbus.Variant
	var path dbus.ObjectPath
	err := conn.Object(secretBus, secretPath).CallWithContext(ctx, service+".OpenSession", 0, "plain", dbus.MakeVariant("")).Store(&output, &path)
	return path, err
}
