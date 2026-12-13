package server

import (
	"context"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/tdebuilt/nidus/internal/testutil"
)

func TestTerminalNeedsEditorRole(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := context.Background()
	secret := make([]byte, 32)
	if err := db.SetSystemSetting(ctx, "jwt_secret", hex.EncodeToString(secret)); err != nil {
		t.Fatalf("set secret: %v", err)
	}
	router := New(testServer(), testConfig(), db)

	for role, want := range map[string]int{
		"viewer": http.StatusForbidden,
		"editor": http.StatusBadRequest, // past the role check, widget_id is missing
		"admin":  http.StatusBadRequest,
	} {
		userID, err := db.CreateUser(ctx, role, "unused-hash", role)
		if err != nil {
			t.Fatalf("create %s: %v", role, err)
		}
		token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"sub": userID, "iat": time.Now().Unix(), "exp": time.Now().Add(time.Hour).Unix(),
		}).SignedString(secret)
		if err != nil {
			t.Fatalf("sign token: %v", err)
		}
		req := httptest.NewRequest(http.MethodGet, "/api/terminal/ws", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != want {
			t.Errorf("%s: expected %d, got %d: %s", role, want, w.Code, w.Body.String())
		}
	}
}
