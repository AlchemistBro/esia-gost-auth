# Развёртывание

> [К оглавлению](./index.md)

`compose.example.yaml` поднимает весь стенд: callback-сервис, туннель ГОСТ
TLS, сервис подписи и Postgres для токенов. Порты на host не публикуются:

```text
Internet
   │
   ▼
nginx :443                       (ваш, сеть esia-backend)
   │
   ▼
esia-callback :8000 ──▶ esia-signer-client ══ГОСТ TLS══▶ signer ──▶ ключ ИС
   │
   ▼
postgres                         (сеть esia-db)
```

nginx завершает TLS и проксирует только нужный route во внутреннюю Docker
network. Значение `redirect_uri` должно точно соответствовать публичному
HTTPS callback URL, зарегистрированному для ИС.

## Подготовка файлов

Перед сборкой оператор локально создаёт:

```text
deploy/cryptopro/*.deb        # пакеты CryptoPro CSP 5.0 для callback-сервиса
gost-tls/vendor/              # CryptoPro CSP 5.0 R2 и stunnel-msspi для signer
gost-tls/certs/, gost-tls/keys/  # сертификаты и ключи туннеля, см. signer.md
certs/tesia-response.cer      # публичный сертификат TESIA выбранного контура
secrets/key-container/        # содержимое каталога ключа *.000 из УЦ
secrets/csp-pin               # PIN контейнера ключа, без перевода строки
config.json                   # из config.example.json, с signer_url
.env                          # из .env.example: SIGN_CONTAINER, PGPASSWORD
```

Ключ ИС и PIN подключаются только к `signer`. Как выпустить сертификаты
туннеля, описано в [сервисе подписи](./signer.md#подготовка).

![C4: развёртывание](../assets/c4-4-deployment.svg)

Эти пути исключены из Git. Не заменяйте placeholders в
`compose.example.yaml` реальными значениями перед commit.

## Docker Compose

Выставьте права (см. [CryptoPro](./cryptopro.md#права-на-файлы-ключа)),
проверьте mounts и запустите:

```bash
cp .env.example .env    # заполните SIGN_CONTAINER и PGPASSWORD
docker compose -f compose.example.yaml build
docker compose -f compose.example.yaml up -d
```

Compose сам поднимает контейнеры по зависимостям: `signer`, затем
`esia-signer-client` и `postgres`, затем `esia-callback`. Таблица
`esia_auth_tokens` создаётся миграцией из `migrations/` при первом запуске
Postgres.

`compose.example.yaml` использует `expose`, а не `ports`. Контейнер
доступен другим участникам network `esia-backend`, но порт 8000 не
публикуется на host.

## Пример nginx

Ниже только нейтральный фрагмент routing. TLS certificate, logging и общие
security headers настраиваются отдельно.

```nginx
upstream esia_callback {
    server esia-callback:8000;
}

server {
    listen 443 ssl;
    server_name service.example.com;

    location /auth/esia/ {
        proxy_pass http://esia_callback;
        proxy_set_header Host $host;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    }
}
```

Если nginx находится в другом Compose project, подключите его к
`esia-backend`. Не направляйте внешний трафик напрямую на container IP.

## Проверка после запуска

```bash
docker compose -f compose.example.yaml ps
docker compose -f compose.example.yaml logs esia-callback
docker compose -f compose.example.yaml logs signer
```

В журнале `esia-callback` должны быть строки `подпись запросов к ЕСИА через
сервис http://esia-signer-client:8080/sign` и `токены ЕСИА сохраняются в
базу`. Проверка туннеля описана в [сервисе подписи](./signer.md#проверка).

Затем начните ручной flow через
`https://service.example.com/auth/esia/login`. Не копируйте callback query,
tokens или cookies в диагностические материалы.

## Обновление

Собирайте image с отдельным immutable tag, сохраняйте предыдущий проверенный
image для rollback и меняйте только callback service. Перед production rollout
проверьте тесты, mounts, network, отсутствие опубликованного порта и полный
ручной E2E.
