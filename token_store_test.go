package main

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestTokenExpiresAt(t *testing.T) {
	now := time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)
	if got := tokenExpiresAt(now, 3600); !got.Equal(now.Add(time.Hour)) {
		t.Fatalf("expires_in=3600: got %v", got)
	}
	if got := tokenExpiresAt(now, 0); !got.Equal(now.Add(time.Hour)) {
		t.Fatalf("expires_in=0 должен давать час: got %v", got)
	}
}

func TestESIALoginValidate(t *testing.T) {
	valid := esiaLogin{OID: "2000511155", AccessToken: "a", IDToken: "i", ExpiresAt: time.Now()}
	if err := valid.validate(); err != nil {
		t.Fatalf("валидная запись не прошла: %v", err)
	}
	for name, mutate := range map[string]func(*esiaLogin){
		"oid":     func(l *esiaLogin) { l.OID = "" },
		"access":  func(l *esiaLogin) { l.AccessToken = "" },
		"id":      func(l *esiaLogin) { l.IDToken = "" },
		"expires": func(l *esiaLogin) { l.ExpiresAt = time.Time{} },
	} {
		login := valid
		mutate(&login)
		if login.validate() == nil {
			t.Fatalf("%s: ожидалась ошибка", name)
		}
	}
}

func TestStoreDisabledWithoutPGHOST(t *testing.T) {
	t.Setenv("PGHOST", "")
	store, err := newPostgresTokenStoreFromEnv(context.Background())
	if err != nil || store != nil {
		t.Fatalf("без PGHOST база должна быть выключена: store=%v err=%v", store, err)
	}
}

// Интеграционный тест: запускается, только если задан ESIA_TEST_PGHOST
// и в базе уже создана таблица из migrations/001_esia_auth_tokens.sql.
func TestPostgresTokenStoreIntegration(t *testing.T) {
	host := os.Getenv("ESIA_TEST_PGHOST")
	if host == "" {
		t.Skip("ESIA_TEST_PGHOST не задан")
	}
	t.Setenv("PGHOST", host)

	store, err := newPostgresTokenStoreFromEnv(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	expires := time.Now().Add(time.Hour).UTC().Truncate(time.Microsecond)
	id, err := store.SaveLogin(context.Background(), esiaLogin{
		OID: "2000511155", FullName: "Сидоров Сидор", Email: "a@b.c",
		AccessToken: "access", IDToken: "id", TokenType: "Bearer", ExpiresAt: expires,
	})
	if err != nil {
		t.Fatal(err)
	}

	var oid int64
	var gotExpires time.Time
	err = store.pool.QueryRow(context.Background(),
		"SELECT esia_oid, expires_at FROM esia_auth_tokens WHERE id = $1", id,
	).Scan(&oid, &gotExpires)
	if err != nil {
		t.Fatal(err)
	}
	if oid != 2000511155 || !gotExpires.Equal(expires) {
		t.Fatalf("сохранилось не то: oid=%d expires=%v", oid, gotExpires)
	}
}
