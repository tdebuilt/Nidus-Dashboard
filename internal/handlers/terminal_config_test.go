package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tdebuilt/nidus/internal/crypto"
	"github.com/tdebuilt/nidus/internal/models"
)

const testSSHPassword = "hunter2-ssh"

// terminalFixture creates a terminal widget through the API and returns a
// function that sends an update to it.
func terminalFixture(t *testing.T) (*WidgetsHandler, int64, func(config string) *httptest.ResponseRecorder) {
	t.Helper()
	h, cat := widgetsHandler(t)
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	if err := h.DB.SetSystemSetting(context.Background(), "encryption_key", key); err != nil {
		t.Fatalf("set key: %v", err)
	}
	r := widgetRouter(h)
	send := func(method, path, config string) *httptest.ResponseRecorder {
		body, _ := json.Marshal(map[string]any{"type": "terminal", "title": "SSH", "config": config, "width": 4, "height": 4})
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(method, path, bytes.NewReader(body)))
		return w
	}

	w := send(http.MethodPost, fmt.Sprintf("/api/categories/%d/widgets", cat.ID),
		`{"host":"10.0.0.1","port":22,"username":"root","password":"`+testSSHPassword+`"}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("create: expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var created models.Widget
	if err := json.NewDecoder(w.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !strings.Contains(created.Config, `"password":"***"`) {
		t.Errorf("create response must mask the password, got %s", created.Config)
	}
	return h, created.ID, func(config string) *httptest.ResponseRecorder {
		return send(http.MethodPut, fmt.Sprintf("/api/widgets/%d", created.ID), config)
	}
}

func storedPassword(t *testing.T, h *WidgetsHandler, id int64) string {
	t.Helper()
	th := &TerminalHandler{DB: h.DB}
	cfg, err := th.loadTerminalConfig(context.Background(), id)
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	return cfg.Password
}

func TestTerminalPasswordStoredEncrypted(t *testing.T) {
	t.Parallel()
	h, id, _ := terminalFixture(t)

	raw, err := h.DB.GetWidget(context.Background(), id)
	if err != nil {
		t.Fatalf("get widget: %v", err)
	}
	if strings.Contains(raw.Config, testSSHPassword) {
		t.Error("password stored in clear text")
	}
	if got := storedPassword(t, h, id); got != testSSHPassword {
		t.Errorf("decrypted password differs: %q", got)
	}
}

func TestTerminalUpdateKeepsPasswordForSameTarget(t *testing.T) {
	t.Parallel()
	h, id, update := terminalFixture(t)

	w := update(`{"host":"10.0.0.1","username":"root","password":"***","font_size":18}`)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	if got := storedPassword(t, h, id); got != testSSHPassword {
		t.Errorf("password not kept: %q", got)
	}
}

func TestTerminalUpdateRefusesPasswordForAnotherTarget(t *testing.T) {
	t.Parallel()
	for name, config := range map[string]string{
		"host":  `{"host":"10.0.0.66","port":22,"username":"root","password":"***"}`,
		"port":  `{"host":"10.0.0.1","port":2222,"username":"root","password":"***"}`,
		"user":  `{"host":"10.0.0.1","port":22,"username":"other","password":"***"}`,
		"empty": `{"host":"10.0.0.66","port":22,"username":"root","password":""}`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			h, id, update := terminalFixture(t)
			if w := update(config); w.Code != http.StatusBadRequest {
				t.Errorf("expected 400, got %d: %s", w.Code, w.Body.String())
			}
			raw, err := h.DB.GetWidget(context.Background(), id)
			if err != nil {
				t.Fatalf("get widget: %v", err)
			}
			if !strings.Contains(raw.Config, `"host":"10.0.0.1"`) {
				t.Errorf("widget changed despite the refusal: %s", raw.Config)
			}
		})
	}
}

func TestTerminalUpdateAcceptsNewPasswordForAnotherTarget(t *testing.T) {
	t.Parallel()
	h, id, update := terminalFixture(t)

	w := update(`{"host":"10.0.0.2","port":22,"username":"root","password":"another"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	if got := storedPassword(t, h, id); got != "another" {
		t.Errorf("new password not stored: %q", got)
	}
}

func TestTerminalCreateFailsWithoutEncryptionKey(t *testing.T) {
	t.Parallel()
	h, cat := widgetsHandler(t)
	body := `{"type":"terminal","title":"SSH","config":"{\"host\":\"h\",\"username\":\"u\",\"password\":\"p\"}"}`
	w := httptest.NewRecorder()
	widgetRouter(h).ServeHTTP(w, httptest.NewRequest(http.MethodPost,
		fmt.Sprintf("/api/categories/%d/widgets", cat.ID), strings.NewReader(body)))
	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d: %s", w.Code, w.Body.String())
	}
}

func TestTerminalRefusesOtherWidgetTypes(t *testing.T) {
	t.Parallel()
	h, cat := widgetsHandler(t)
	widget, err := h.DB.CreateWidget(context.Background(), cat.ID, "docker", "Docker",
		`{"host":"10.0.0.1","username":"root"}`, 0, 0, 4, 4)
	if err != nil {
		t.Fatalf("create widget: %v", err)
	}
	th := &TerminalHandler{DB: h.DB}
	if _, err := th.loadTerminalConfig(context.Background(), widget.ID); err == nil {
		t.Error("expected an error for a widget that is not a terminal")
	}
}
