package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// fakeCSPTest пишет скрипт, который ведёт себя как csptest: кладёт байты 01 02 03 в файл после -out.
func fakeCSPTest(t *testing.T, body string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("фейковый csptest — shell-скрипт, нужен Linux")
	}
	path := filepath.Join(t.TempDir(), "csptest")
	script := "#!/bin/sh\n" + body + "\n"
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestCSPTestSignerReversesSignature(t *testing.T) {
	csptest := fakeCSPTest(t, `
while [ $# -gt 0 ]; do
  if [ "$1" = "-out" ]; then printf '\001\002\003' > "$2"; fi
  shift
done`)
	s := CSPTestSigner{CSPTestPath: csptest, Container: "test"}

	got, err := s.Sign(context.Background(), []byte("data"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, []byte{3, 2, 1}) {
		t.Fatalf("signature = %x, want 030201", got)
	}
}

func TestCSPTestSignerFailure(t *testing.T) {
	s := CSPTestSigner{CSPTestPath: fakeCSPTest(t, "echo boom >&2; exit 1"), Container: "test"}
	if _, err := s.Sign(context.Background(), []byte("data")); err == nil {
		t.Fatal("ожидалась ошибка")
	}
}

func TestCSPTestSignerTimeout(t *testing.T) {
	s := CSPTestSigner{CSPTestPath: fakeCSPTest(t, "exec sleep 5"), Container: "test"}
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	_, err := s.Sign(ctx, []byte("data"))
	if !errors.Is(err, ErrSignTimeout) {
		t.Fatalf("err = %v, want ErrSignTimeout", err)
	}
}
