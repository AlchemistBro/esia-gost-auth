package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Signer подписывает данные закрытым ключом информационной системы.
type Signer interface {
	Sign(ctx context.Context, data []byte) ([]byte, error)
}

// ErrSignTimeout — csptest не уложился в отведённое время.
var ErrSignTimeout = errors.New("подпись не уложилась в таймаут")

// CSPTestSigner подписывает через утилиту csptest так же, как
// LocalCryptoPro из go-api-epgu в esia-auth: ГОСТ Р 34.10-2012 (256 бит),
// ключ обмена, порядок байтов подписи развёрнут.
type CSPTestSigner struct {
	CSPTestPath string
	Container   string
}

func (s CSPTestSigner) Sign(ctx context.Context, data []byte) ([]byte, error) {
	tempDir, err := os.MkdirTemp("", "sign-")
	if err != nil {
		return nil, fmt.Errorf("не удалось создать временную папку: %w", err)
	}
	defer os.RemoveAll(tempDir)

	dataPath := filepath.Join(tempDir, "data.bin")
	signaturePath := filepath.Join(tempDir, "signature.bin")

	if err := os.WriteFile(dataPath, data, 0o600); err != nil {
		return nil, fmt.Errorf("не удалось записать данные: %w", err)
	}

	cmd := exec.CommandContext(ctx, s.CSPTestPath,
		"-keys",
		"-sign", "GOST12_256",
		"-cont", s.Container,
		"-keytype", "exchange",
		"-in", dataPath,
		"-out", signaturePath,
	)
	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output

	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, ErrSignTimeout
		}
		// В выводе csptest нет PIN: обёртка передаёт его аргументом, а csptest аргументы не печатает.
		return nil, fmt.Errorf("csptest: %w: %s", err, lastLines(output.String(), 5))
	}

	signature, err := os.ReadFile(signaturePath)
	if err != nil {
		return nil, fmt.Errorf("не удалось прочитать подпись: %w", err)
	}
	if len(signature) == 0 {
		return nil, errors.New("csptest вернул пустую подпись")
	}

	reverse(signature)
	return signature, nil
}

// reverse разворачивает порядок байтов: csptest пишет подпись в little-endian,
// а ЕСИА ждёт big-endian (см. http://www.gogost.cypherpunks.ru/FAQ.html).
func reverse(b []byte) {
	for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
		b[i], b[j] = b[j], b[i]
	}
}

func lastLines(s string, n int) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, " | ")
}
