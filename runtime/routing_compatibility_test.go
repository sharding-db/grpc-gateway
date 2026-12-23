package runtime

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGatewayRoutingCompatibility(t *testing.T) {
	mux := NewServeMux()
	read := MustPattern(NewPattern(1, []int{2, 0}, []string{"ready"}, ""))
	write := MustPattern(NewPattern(1, []int{2, 0}, []string{"events"}, ""))
	mux.Handle(http.MethodGet, read, func(w http.ResponseWriter, r *http.Request, params map[string]string) {
		_, _ = w.Write([]byte("ready"))
	})
	mux.Handle(http.MethodPost, write, func(w http.ResponseWriter, r *http.Request, params map[string]string) {
		w.WriteHeader(http.StatusAccepted)
	})

	for _, tc := range []struct {
		name        string
		method      string
		path        string
		contentType string
		status      int
	}{
		{"read", http.MethodGet, "/ready", "", http.StatusOK},
		{"write", http.MethodPost, "/events", "application/json", http.StatusAccepted},
		{"legacy GET form", http.MethodPost, "/ready", "application/x-www-form-urlencoded", http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			request := httptest.NewRequest(tc.method, tc.path, strings.NewReader(""))
			if tc.contentType != "" {
				request.Header.Set("Content-Type", tc.contentType)
			}
			recorder := httptest.NewRecorder()
			mux.ServeHTTP(recorder, request)
			if recorder.Code != tc.status {
				t.Fatalf("got status %d, want %d", recorder.Code, tc.status)
			}
		})
	}
}
