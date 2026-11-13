package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRemoteSignerReturnsSignature(t *testing.T) {
	var gotBody []byte
	var gotMethod string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotBody, _ = io.ReadAll(r.Body)
		w.Write([]byte{1, 2, 3})
	}))
	defer server.Close()

	signer := newRemoteSigner(server.URL+"/sign", "hash")
	signature, err := signer.Sign([]byte("data"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(signature, []byte{1, 2, 3}) {
		t.Fatalf("signature = %x", signature)
	}
	if gotMethod != http.MethodPost || string(gotBody) != "data" {
		t.Fatalf("request = %s %q", gotMethod, gotBody)
	}
	if signer.CertHash() != "hash" {
		t.Fatalf("CertHash = %q", signer.CertHash())
	}
}

func TestRemoteSignerErrors(t *testing.T) {
	tests := []struct {
		name    string
		handler http.HandlerFunc
	}{
		{"error status", func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "не удалось подписать данные", http.StatusInternalServerError)
		}},
		{"empty signature", func(w http.ResponseWriter, r *http.Request) {}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(tt.handler)
			defer server.Close()

			if _, err := newRemoteSigner(server.URL, "hash").Sign([]byte("data")); err == nil {
				t.Fatal("ожидалась ошибка")
			}
		})
	}
}

func TestRemoteSignerUnavailable(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	url := server.URL
	server.Close()

	if _, err := newRemoteSigner(url, "hash").Sign([]byte("data")); err == nil {
		t.Fatal("ожидалась ошибка")
	}
}
