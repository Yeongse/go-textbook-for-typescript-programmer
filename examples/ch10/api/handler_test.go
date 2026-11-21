package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCreateUser(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
	}{
		{"正しい入力", `{"name": "alice"}`, http.StatusCreated},
		{"名前が空", `{"name": ""}`, http.StatusBadRequest},
		{"JSONでない", `name=alice`, http.StatusBadRequest},
	}
	mux := NewMux()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/users", strings.NewReader(tt.body))
			rec := httptest.NewRecorder()

			mux.ServeHTTP(rec, req) // Handlerを直接呼ぶ

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if tt.wantStatus != http.StatusCreated {
				return
			}
			var got User
			if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if got.Name != "alice" {
				t.Errorf("name = %q, want %q", got.Name, "alice")
			}
		})
	}
}
