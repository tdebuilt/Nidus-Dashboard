package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/tdebuilt/nidus/internal/crypto"
	"github.com/tdebuilt/nidus/internal/database"
	"github.com/tdebuilt/nidus/internal/models"
)

const (
	terminalWidgetType = "terminal"
	maskedPassword     = "***"
	defaultSSHPort     = 22
)

// errPasswordRequired is returned when a terminal widget is pointed at another
// host, port or user without typing its password again. Reusing the stored one
// would send it to a server it was never meant for.
var errPasswordRequired = errors.New("enter the SSH password again when changing the host, port or username")

// encryptTerminalConfig encrypts the password of a terminal widget config. It
// fails rather than let a password reach the database in clear text.
func (h *WidgetsHandler) encryptTerminalConfig(ctx context.Context, config string) (string, error) {
	cfg, err := parseTerminalConfig(config)
	if err != nil {
		return "", err
	}
	// Only the server may set these. Typing the password again also forgets the
	// server key, which is how a new one gets accepted.
	delete(cfg, "_encrypted")
	delete(cfg, "host_key")

	pw, _ := cfg["password"].(string)
	if pw == "" || pw == maskedPassword {
		cfg["password"] = ""
		return marshalTerminalConfig(cfg)
	}

	encKey, err := h.DB.GetSystemSetting(ctx, "encryption_key")
	if err != nil {
		return "", fmt.Errorf("read encryption key: %w", err)
	}
	if encKey == "" {
		return "", errors.New("encryption key not available")
	}
	encrypted, err := crypto.Encrypt(pw, encKey)
	if err != nil {
		return "", fmt.Errorf("encrypt SSH password: %w", err)
	}
	cfg["password"] = encrypted
	cfg["_encrypted"] = true
	return marshalTerminalConfig(cfg)
}

// updatedTerminalConfig prepares a terminal config for an update. A masked or
// empty password keeps the stored one, as long as the SSH target is the same.
func (h *WidgetsHandler) updatedTerminalConfig(ctx context.Context, widgetID int64, config string) (string, error) {
	cfg, err := parseTerminalConfig(config)
	if err != nil {
		return "", err
	}
	if pw, _ := cfg["password"].(string); pw != "" && pw != maskedPassword {
		return h.encryptTerminalConfig(ctx, config)
	}

	existing, err := h.DB.GetWidget(ctx, widgetID)
	if err != nil {
		return "", err
	}
	if existing == nil || existing.Type != terminalWidgetType {
		return h.encryptTerminalConfig(ctx, config)
	}
	stored, err := parseTerminalConfig(existing.Config)
	if err != nil {
		return "", err
	}
	storedPassword, _ := stored["password"].(string)
	if storedPassword == "" {
		return h.encryptTerminalConfig(ctx, config)
	}
	if sshTarget(cfg) != sshTarget(stored) {
		return "", errPasswordRequired
	}

	cfg["password"] = storedPassword
	cfg["_encrypted"] = stored["_encrypted"]
	delete(cfg, "host_key")
	if key, ok := stored["host_key"]; ok {
		cfg["host_key"] = key
	}
	return marshalTerminalConfig(cfg)
}

// writeTerminalConfigError answers a failed terminal widget update.
func writeTerminalConfigError(w http.ResponseWriter, widgetID int64, err error) {
	switch {
	case errors.Is(err, errPasswordRequired):
		writeJSON(w, http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
	case errors.Is(err, database.ErrNotFound):
		writeJSON(w, http.StatusNotFound, models.ErrorResponse{Error: "widget not found"})
	default:
		slog.Error("widgets: failed to secure terminal config", "id", widgetID, "error", err)
		writeJSON(w, http.StatusInternalServerError, models.ErrorResponse{Error: "failed to secure the SSH password"})
	}
}

// maskWidget hides the SSH password of a terminal widget in API responses.
func maskWidget(w *models.Widget) {
	if w != nil && w.Type == terminalWidgetType {
		w.Config = maskTerminalConfig(w.Config)
	}
}

// maskTerminalConfig replaces the password with "***" for API responses.
func maskTerminalConfig(config string) string {
	cfg, err := parseTerminalConfig(config)
	if err != nil {
		return "{}"
	}
	delete(cfg, "_encrypted")
	delete(cfg, "host_key")
	if pw, _ := cfg["password"].(string); pw != "" {
		cfg["password"] = maskedPassword
	}
	out, err := marshalTerminalConfig(cfg)
	if err != nil {
		return "{}"
	}
	return out
}

// sshTarget identifies the server and account a password belongs to.
func sshTarget(cfg map[string]interface{}) string {
	host, _ := cfg["host"].(string)
	user, _ := cfg["username"].(string)
	port, _ := cfg["port"].(float64)
	if port == 0 {
		port = defaultSSHPort
	}
	return fmt.Sprintf("%q@%q:%v", user, host, port)
}

func parseTerminalConfig(config string) (map[string]interface{}, error) {
	cfg := map[string]interface{}{}
	if config == "" {
		return cfg, nil
	}
	if err := json.Unmarshal([]byte(config), &cfg); err != nil || cfg == nil {
		return nil, errors.New("invalid widget config")
	}
	return cfg, nil
}

func marshalTerminalConfig(cfg map[string]interface{}) (string, error) {
	out, err := json.Marshal(cfg)
	if err != nil {
		return "", fmt.Errorf("encode widget config: %w", err)
	}
	return string(out), nil
}
