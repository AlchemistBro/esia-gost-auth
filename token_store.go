package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// esiaLogin — то, что сохраняем после успешного входа через ЕСИА.
type esiaLogin struct {
	OID         string
	FullName    string
	Email       string
	AccessToken string
	IDToken     string
	TokenType   string
	ExpiresAt   time.Time
}

type tokenStore interface {
	SaveLogin(ctx context.Context, login esiaLogin) (int64, error)
}

type postgresTokenStore struct {
	pool *pgxpool.Pool
}

const insertESIALoginSQL = `
INSERT INTO esia_auth_tokens
    (esia_oid, full_name, email, access_token, id_token, token_type, expires_at)
VALUES
    ($1, $2, $3, $4, $5, $6, $7)
RETURNING id`

// newPostgresTokenStoreFromEnv подключается к Postgres по стандартным переменным
// libpq: PGHOST, PGPORT, PGDATABASE, PGUSER, а пароль берёт из PGPASSFILE
// (или PGPASSWORD). Если PGHOST не задан, база выключена и возвращается nil.
func newPostgresTokenStoreFromEnv(ctx context.Context) (*postgresTokenStore, error) {
	if os.Getenv("PGHOST") == "" {
		return nil, nil
	}

	config, err := pgxpool.ParseConfig("")
	if err != nil {
		return nil, fmt.Errorf("настройки подключения к базе: %w", err)
	}
	config.MaxConns = 4

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("подключение к базе: %w", err)
	}

	return &postgresTokenStore{pool: pool}, nil
}

func (s *postgresTokenStore) Ping(ctx context.Context) error {
	return s.pool.Ping(ctx)
}

func (s *postgresTokenStore) Close() {
	s.pool.Close()
}

func (s *postgresTokenStore) SaveLogin(ctx context.Context, login esiaLogin) (int64, error) {
	if err := login.validate(); err != nil {
		return 0, err
	}
	oid, err := strconv.ParseInt(login.OID, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("OID не помещается в bigint: %w", err)
	}

	var id int64
	err = s.pool.QueryRow(
		ctx,
		insertESIALoginSQL,
		oid,
		login.FullName,
		login.Email,
		login.AccessToken,
		login.IDToken,
		login.TokenType,
		login.ExpiresAt,
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("запись токена в базу: %w", err)
	}

	return id, nil
}

func (l esiaLogin) validate() error {
	switch {
	case l.OID == "":
		return errors.New("пустой OID")
	case l.AccessToken == "":
		return errors.New("пустой access token")
	case l.IDToken == "":
		return errors.New("пустой ID token")
	case l.ExpiresAt.IsZero():
		return errors.New("не задан срок действия токена")
	}
	return nil
}

// tokenExpiresAt считает момент истечения access token. Если ЕСИА не прислала
// expires_in, считаем срок в час: столько ЕСИА выдаёт маркер по умолчанию.
func tokenExpiresAt(now time.Time, expiresIn int) time.Time {
	if expiresIn <= 0 {
		expiresIn = 3600
	}
	return now.Add(time.Duration(expiresIn) * time.Second)
}
