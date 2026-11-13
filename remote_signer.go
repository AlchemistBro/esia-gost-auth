package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// remoteSigner подписывает запросы к ЕСИА через внешний сервис signer
// (POST с байтами в теле, в ответ подпись в том же формате, что у LocalCryptoPro).
// Сам ключ ИС лежит только у signer.
type remoteSigner struct {
	url      string
	certHash string
	client   *http.Client
}

func newRemoteSigner(url, certHash string) *remoteSigner {
	return &remoteSigner{
		url:      url,
		certHash: certHash,
		client:   &http.Client{Timeout: 20 * time.Second},
	}
}

func (s *remoteSigner) CertHash() string {
	return s.certHash
}

func (s *remoteSigner) Sign(data []byte) ([]byte, error) {
	resp, err := s.client.Post(s.url, "application/octet-stream", bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("сервис подписи недоступен: %w", err)
	}
	defer resp.Body.Close()

	// Подпись ГОСТ 2012-256 — 64 байта, больше килобайта в ответе быть не должно.
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1024))
	if err != nil {
		return nil, fmt.Errorf("не удалось прочитать ответ сервиса подписи: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(
			"сервис подписи ответил %d: %s",
			resp.StatusCode,
			strings.TrimSpace(string(body)),
		)
	}
	if len(body) == 0 {
		return nil, errors.New("сервис подписи вернул пустую подпись")
	}

	return body, nil
}
