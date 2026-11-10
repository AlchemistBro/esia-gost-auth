package main

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type fakeSigner struct {
	signature []byte
	err       error
	got       []byte
}

func (f *fakeSigner) Sign(ctx context.Context, data []byte) ([]byte, error) {
	f.got = data
	return f.signature, f.err
}

func do(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	return rec
}

func TestSignReturnsSignature(t *testing.T) {
	f := &fakeSigner{signature: []byte{1, 2, 3}}
	rec := do(t, newHandler(f, 1024, time.Second), http.MethodPost, "/sign", "hello")

	if rec.Code != http.StatusOK {
		t.Fatalf("code = %d, body = %q", rec.Code, rec.Body.String())
	}
	if !bytes.Equal(rec.Body.Bytes(), []byte{1, 2, 3}) {
		t.Fatalf("body = %x", rec.Body.Bytes())
	}
	if string(f.got) != "hello" {
		t.Fatalf("signer got %q", f.got)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/octet-stream" {
		t.Fatalf("Content-Type = %q", ct)
	}
}

func TestSignErrors(t *testing.T) {
	tests := []struct {
		name   string
		method string
		body   string
		err    error
		want   int
	}{
		{"empty body", http.MethodPost, "", nil, http.StatusBadRequest},
		{"too large", http.MethodPost, strings.Repeat("x", 11), nil, http.StatusRequestEntityTooLarge},
		{"wrong method", http.MethodGet, "", nil, http.StatusMethodNotAllowed},
		{"timeout", http.MethodPost, "data", ErrSignTimeout, http.StatusGatewayTimeout},
		{"csptest failed", http.MethodPost, "data", errors.New("csptest: exit status 1"), http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &fakeSigner{signature: []byte{1}, err: tt.err}
			rec := do(t, newHandler(f, 10, time.Second), tt.method, "/sign", tt.body)
			if rec.Code != tt.want {
				t.Fatalf("code = %d, want %d, body = %q", rec.Code, tt.want, rec.Body.String())
			}
		})
	}
}

func TestSignErrorDoesNotLeakDetails(t *testing.T) {
	f := &fakeSigner{err: errors.New("csptest: secret details")}
	rec := do(t, newHandler(f, 1024, time.Second), http.MethodPost, "/sign", "data")
	if strings.Contains(rec.Body.String(), "secret") {
		t.Fatalf("ответ раскрывает детали ошибки: %q", rec.Body.String())
	}
}

func TestHealth(t *testing.T) {
	rec := do(t, newHandler(&fakeSigner{}, 1024, time.Second), http.MethodGet, "/health", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("code = %d", rec.Code)
	}
}
