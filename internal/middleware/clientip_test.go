package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClientIP(t *testing.T) {
	t.Parallel()
	proxy := []string{"10.0.0.2/32"}
	tests := []struct {
		name    string
		trusted []string
		peer    string
		xff     string
		want    string
	}{
		{"no proxy declared, header ignored", nil, "10.0.0.9:1234", "1.2.3.4", "10.0.0.9:1234"},
		{"trusted proxy", proxy, "10.0.0.2:1234", "1.2.3.4", "1.2.3.4"},
		{"forged entry before the real one", proxy, "10.0.0.2:1234", "6.6.6.6, 1.2.3.4", "1.2.3.4"},
		{"direct client forging the header", proxy, "10.0.0.9:1234", "1.2.3.4", "10.0.0.9"},
		{"trusted proxy without header", proxy, "10.0.0.2:1234", "", "10.0.0.2:1234"},
		{"trusted proxy with garbage", proxy, "10.0.0.2:1234", "not-an-ip", "10.0.0.2:1234"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var got string
			h := ClientIP(tt.trusted)(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { got = r.RemoteAddr }))
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.RemoteAddr = tt.peer
			req.Header.Set("X-Real-IP", "7.7.7.7")
			req.Header.Set("True-Client-IP", "8.8.8.8")
			if tt.xff != "" {
				req.Header.Set("X-Forwarded-For", tt.xff)
			}
			h.ServeHTTP(httptest.NewRecorder(), req)
			if got != tt.want {
				t.Errorf("expected %q, got %q", tt.want, got)
			}
		})
	}
}
