package handlers

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"golang.org/x/crypto/ssh"
)

// fakeSSHServer answers password logins and echoes what it receives.
type fakeSSHServer struct {
	host      string
	port      int
	key       atomic.Pointer[ssh.Signer]
	passwords atomic.Int32 // password attempts received
}

func newHostKey(t *testing.T) ssh.Signer {
	t.Helper()
	_, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	signer, err := ssh.NewSignerFromKey(private)
	if err != nil {
		t.Fatalf("signer: %v", err)
	}
	return signer
}

func startFakeSSHServer(t *testing.T) *fakeSSHServer {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { listener.Close() })
	addr := listener.Addr().(*net.TCPAddr)
	s := &fakeSSHServer{host: addr.IP.String(), port: addr.Port}
	s.setKey(newHostKey(t))
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go s.serve(conn)
		}
	}()
	return s
}

func (s *fakeSSHServer) setKey(key ssh.Signer) { s.key.Store(&key) }

func (s *fakeSSHServer) serve(conn net.Conn) {
	defer conn.Close()
	config := &ssh.ServerConfig{
		PasswordCallback: func(_ ssh.ConnMetadata, password []byte) (*ssh.Permissions, error) {
			s.passwords.Add(1)
			if string(password) != testSSHPassword {
				return nil, errors.New("wrong password")
			}
			return nil, nil
		},
	}
	config.AddHostKey(*s.key.Load())
	_, channels, requests, err := ssh.NewServerConn(conn, config)
	if err != nil {
		return
	}
	go ssh.DiscardRequests(requests)
	for newChannel := range channels {
		channel, channelRequests, err := newChannel.Accept()
		if err != nil {
			return
		}
		go func() {
			for req := range channelRequests {
				_ = req.Reply(true, nil)
			}
		}()
		go func() { _, _ = io.Copy(channel, channel) }()
	}
}

// terminalAnswer opens the terminal like the browser does, types "ping" and
// returns the echo, or the error frame.
func terminalAnswer(t *testing.T, h *WidgetsHandler, widgetID int64) string {
	t.Helper()
	terminal := &TerminalHandler{DB: h.DB}
	server := httptest.NewServer(http.HandlerFunc(terminal.HandleWS))
	defer server.Close()

	url := fmt.Sprintf("ws%s/?widget_id=%d", strings.TrimPrefix(server.URL, "http"), widgetID)
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close()
	_ = conn.SetReadDeadline(time.Now().Add(15 * time.Second))
	input, _ := json.Marshal(terminalMsg{Type: "input", Data: base64.StdEncoding.EncodeToString([]byte("ping"))})
	if err := conn.WriteMessage(websocket.TextMessage, input); err != nil {
		t.Fatalf("write: %v", err)
	}
	_, answer, err := conn.ReadMessage()
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	return string(answer)
}

func TestTerminalChecksTheServerKey(t *testing.T) {
	t.Parallel()
	server := startFakeSSHServer(t)
	h, id, update := terminalFixture(t)
	config := func(password string) string {
		return fmt.Sprintf(`{"host":%q,"port":%d,"username":"root","password":%q}`, server.host, server.port, password)
	}
	if w := update(config(testSSHPassword)); w.Code != 200 {
		t.Fatalf("point the widget to the test server: %d %s", w.Code, w.Body.String())
	}

	if got := terminalAnswer(t, h, id); got != "ping" {
		t.Fatalf("first connection: expected the echo, got %q", got)
	}
	widget, err := h.DB.GetWidget(context.Background(), id)
	if err != nil {
		t.Fatalf("get widget: %v", err)
	}
	if !strings.Contains(widget.Config, `"host_key"`) {
		t.Fatal("server key not stored on the first connection")
	}

	// An unrelated change keeps the key
	if w := update(config(maskedPassword)); w.Code != 200 || strings.Contains(w.Body.String(), "host_key") {
		t.Fatalf("update: %d %s", w.Code, w.Body.String())
	}
	if got := terminalAnswer(t, h, id); got != "ping" {
		t.Fatalf("same key: expected the echo, got %q", got)
	}

	// Another server at the same address must not get the password
	server.setKey(newHostKey(t))
	attempts := server.passwords.Load()
	if got := terminalAnswer(t, h, id); !strings.Contains(got, "server key has changed") {
		t.Fatalf("new key: expected a refusal, got %q", got)
	}
	if server.passwords.Load() != attempts {
		t.Error("password sent to a server whose key changed")
	}

	// Typing the password again accepts the new key
	if w := update(config(testSSHPassword)); w.Code != 200 {
		t.Fatalf("update: %d %s", w.Code, w.Body.String())
	}
	if got := terminalAnswer(t, h, id); got != "ping" {
		t.Fatalf("after accepting the new key: expected the echo, got %q", got)
	}
}
