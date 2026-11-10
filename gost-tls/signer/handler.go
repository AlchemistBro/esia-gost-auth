package main

import (
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"time"
)

type handler struct {
	signer      Signer
	maxBody     int64
	signTimeout time.Duration
}

func newHandler(signer Signer, maxBody int64, signTimeout time.Duration) http.Handler {
	h := handler{signer: signer, maxBody: maxBody, signTimeout: signTimeout}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /sign", h.sign)
	mux.HandleFunc("GET /health", h.health)
	return mux
}

// sign: тело запроса — байты для подписи, ответ — подпись (64 байта для ГОСТ 2012-256).
func (h handler) sign(w http.ResponseWriter, r *http.Request) {
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, h.maxBody))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			http.Error(w, "тело запроса больше допустимого", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "не удалось прочитать тело запроса", http.StatusBadRequest)
		return
	}
	if len(data) == 0 {
		http.Error(w, "пустое тело запроса", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), h.signTimeout)
	defer cancel()

	signature, err := h.signer.Sign(ctx, data)
	if err != nil {
		log.Printf("sign: %v", err)
		if errors.Is(err, ErrSignTimeout) {
			http.Error(w, "подпись не уложилась в таймаут", http.StatusGatewayTimeout)
			return
		}
		http.Error(w, "не удалось подписать данные", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/octet-stream")
	w.Write(signature)
}

func (h handler) health(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("ok\n"))
}
