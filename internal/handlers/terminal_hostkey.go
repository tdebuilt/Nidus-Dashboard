package handlers

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net"

	"golang.org/x/crypto/ssh"
)

// hostKeyChangedError is returned when a server shows another key than the one
// it had on the first connection.
type hostKeyChangedError struct {
	known, offered string
}

func (e *hostKeyChangedError) Error() string {
	return fmt.Sprintf("the server key has changed (known %s, offered %s): the password was not sent. "+
		"If you reinstalled this server, type the password again in the widget settings to accept the new key",
		e.known, e.offered)
}

// hostKeyPolicy trusts the key of a server on the first connection, then
// requires the same one. It runs before the password is sent.
type hostKeyPolicy struct {
	known string                 // base64 key, empty before the first connection
	save  func(key string) error // keeps the key seen on the first connection
}

func (p hostKeyPolicy) check(_ string, _ net.Addr, key ssh.PublicKey) error {
	if p.known == "" {
		return p.save(base64.StdEncoding.EncodeToString(key.Marshal()))
	}
	known, err := p.knownKey()
	if err != nil {
		return err
	}
	if !bytes.Equal(known.Marshal(), key.Marshal()) {
		return &hostKeyChangedError{known: ssh.FingerprintSHA256(known), offered: ssh.FingerprintSHA256(key)}
	}
	return nil
}

func (p hostKeyPolicy) knownKey() (ssh.PublicKey, error) {
	raw, err := base64.StdEncoding.DecodeString(p.known)
	if err != nil {
		return nil, errors.New("invalid stored server key")
	}
	key, err := ssh.ParsePublicKey(raw)
	if err != nil {
		return nil, errors.New("invalid stored server key")
	}
	return key, nil
}

// algorithms asks the server for the kind of key already known. A server has
// several keys, and another one would look like a change.
func (p hostKeyPolicy) algorithms() []string {
	if p.known == "" {
		return nil
	}
	key, err := p.knownKey()
	if err != nil {
		return nil // check reports it
	}
	if key.Type() == ssh.KeyAlgoRSA {
		return []string{ssh.KeyAlgoRSASHA512, ssh.KeyAlgoRSASHA256}
	}
	return []string{key.Type()}
}

// saveHostKey stores the key of a server in its widget, unless the widget
// changed since rawConfig was read.
func (h *TerminalHandler) saveHostKey(ctx context.Context, widgetID int64, rawConfig, key string) error {
	cfg, err := parseTerminalConfig(rawConfig)
	if err != nil {
		return err
	}
	cfg["host_key"] = key
	updated, err := marshalTerminalConfig(cfg)
	if err != nil {
		return err
	}
	saved, err := h.DB.ReplaceWidgetConfig(ctx, widgetID, rawConfig, updated)
	if err != nil {
		return fmt.Errorf("save the server key: %w", err)
	}
	if saved {
		return nil
	}

	// Another tab may have connected first: accept the key it stored
	current, err := h.loadTerminalConfig(ctx, widgetID)
	if err != nil {
		return err
	}
	if current.HostKey != key {
		return errors.New("the widget changed during the connection, connect again")
	}
	return nil
}
