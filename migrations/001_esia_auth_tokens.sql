-- Токены, выданные ЕСИА после успешного входа пользователя через esia-auth.
-- Одна строка на один вход: повторный вход того же человека добавляет новую строку.
CREATE TABLE IF NOT EXISTS esia_auth_tokens (
    id            bigserial   PRIMARY KEY,
    esia_oid      bigint      NOT NULL,             -- OID пользователя в ЕСИА (sub из ID token)
    full_name     text        NOT NULL DEFAULT '',  -- ФИО из REST API ЕСИА, если дано согласие
    email         text        NOT NULL DEFAULT '',  -- email из REST API ЕСИА, если дано согласие
    access_token  text        NOT NULL,             -- маркер доступа ЕСИА (JWT)
    id_token      text        NOT NULL,             -- ID token ЕСИА, подпись уже проверена сервисом
    token_type    text        NOT NULL DEFAULT '',  -- обычно Bearer
    expires_at    timestamptz NOT NULL,             -- когда истекает access_token
    created_at    timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS esia_auth_tokens_oid_created_idx
    ON esia_auth_tokens (esia_oid, created_at DESC);

COMMENT ON TABLE esia_auth_tokens IS 'Токены ЕСИА, полученные esia-auth после успешного входа';
