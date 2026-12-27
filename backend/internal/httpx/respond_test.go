package httpx

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDecodeJSON(t *testing.T) {
	type input struct {
		Email string `json:"email"`
	}
	tests := []struct {
		name    string
		body    string
		wantErr string // "" means success expected
	}{
		{"valid", `{"email":"a@b.com"}`, ""},
		{"empty body", ``, "empty"},
		{"malformed", `{"email":`, "malformed"},
		{"wrong type", `{"email":123}`, "wrong type"},
		{"unknown field (typo)", `{"emial":"a@b.com"}`, "unknown field"},
		{"two objects", `{"email":"a"}{"email":"b"}`, "single JSON object"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/", strings.NewReader(tt.body))
			var dst input
			err := DecodeJSON(httptest.NewRecorder(), req, &dst)

			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("error = %v, want it to contain %q", err, tt.wantErr)
			}
		})
	}
}
