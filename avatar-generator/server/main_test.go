package main

import (
	"avatar-generator/internal/avatar"
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGenerateAvatar(t *testing.T) {
	cfg := avatar.DefaultConfig()
	cfg.ColorsPath = "../internal/colors.json"
	cfg.FontPath = "../assets/font.ttf"

	generator := avatar.NewGenerator(cfg)

	jsonBody := []byte(
		`{"email":"alex@gmail.com"}`,
	)

	req := httptest.NewRequest(
		http.MethodPost,
		"/generate",
		bytes.NewBuffer(jsonBody),
	)

	req.Header.Set(
		"Content-Type",
		"application/json",
	)

	w := httptest.NewRecorder()

	generateAvatar(w, req, generator)

	resp := w.Result()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf(
			"expected status 200, got %d, body: %s",
			resp.StatusCode,
			w.Body.String(),
		)
	}
}
