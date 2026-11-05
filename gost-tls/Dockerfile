# Сборка сервиса подписи.
FROM golang:1.25.5-bookworm AS builder

WORKDIR /src
COPY signer/ ./
RUN CGO_ENABLED=0 go build -o /out/signer .


# Образ для обоих концов туннеля: КриптоПро CSP (те же пакеты, что у esia-auth)
# + stunnel-msspi (stunnel, который делает TLS через КриптоПро, а не через OpenSSL)
# + сервис подписи signer.
FROM debian:12-slim

# Папка с пакетами КриптоПро. Берём 5.0.12000 (R2): у её пробной лицензии есть роль
# TLS-сервера, а у 5.0.13700 (R3) — нет.
ARG CSP_DEBS=vendor/cryptopro-r2
COPY ${CSP_DEBS}/*.deb /tmp/cryptopro/

# curl и openssl нужны только для проверок.
RUN apt-get update \
    && apt-get install -y --no-install-recommends \
        ca-certificates \
        curl \
        openssl \
        /tmp/cryptopro/*.deb \
    && rm -rf \
        /tmp/cryptopro \
        /var/lib/apt/lists/*

COPY vendor/stunnel-msspi /usr/local/bin/stunnel-msspi
COPY --from=builder /out/signer /usr/local/bin/signer
COPY scripts/ /opt/gost-tls/

ENTRYPOINT ["/opt/gost-tls/entrypoint.sh"]
