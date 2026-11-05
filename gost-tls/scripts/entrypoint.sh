#!/bin/sh
# Запуск одного конца туннеля. Роль задаётся переменной ROLE:
#   ROLE=signer: сервис подписи на 127.0.0.1:8080, снаружи ГОСТ TLS на :8443
#                (пускает только клиентов, чьи сертификаты перечислены в $ALLOWED_CLIENTS)
#   ROLE=client: принимает обычный http на $ACCEPT (по умолчанию 127.0.0.1:8080)
#                и шлёт его по ГОСТ TLS на signer:8443
# TLS_NAME — имя своего ключевого контейнера и сертификата (signer, esia-auth).
set -eu
CSP=/opt/cprocsp/bin/amd64
CONF=/tmp/stunnel.conf

# Корень тестового УЦ кладём в доверенные, иначе цепочку собеседника не проверить.
$CSP/certmgr -inst -store mRoot -file /certs/test-ca-root.cer >/dev/null

# Свой TLS-сертификат лежит в ключевом контейнере: ставим его в личное
# хранилище со ссылкой на ключ и узнаём отпечаток, по нему его найдёт stunnel.
CONT="\\\\.\\HDIMAGE\\$TLS_NAME"
$CSP/certmgr -inst -store uMy -cont "$CONT" >/dev/null
THUMB=$($CSP/certmgr -list -cont "$CONT" | sed -n 's/^SHA1 Thumbprint *: *//p' | head -1)
if [ -z "$THUMB" ]; then
    echo "не найден сертификат в ключевом контейнере $TLS_NAME" >&2
    exit 1
fi

case "${ROLE:-}" in
signer)
    # Проверка клиента в два слоя:
    #   verifyChain — сертификат выдан нашим (тестовым) УЦ;
    #   verifyPeer  — и это именно один из разрешённых сертификатов: он должен лежать
    #                 в хранилище AddressBook. Без этого прошёл бы любой сертификат
    #                 публичного тестового УЦ (checkHost на стороне сервера не работает).
    for name in ${ALLOWED_CLIENTS:?не задан ALLOWED_CLIENTS}; do
        # В /certs/<имя>.cer цепочка из УЦ и клиента, берём только сертификат клиента.
        openssl pkcs7 -in "/certs/$name.cer" -print_certs \
            | awk -v cn="subject=CN = $name," 'index($0, "subject=") == 1 { keep = index($0, cn) == 1 } keep' \
            | sed -n '/BEGIN/,/END/p' > "/tmp/$name.pem"
        if ! grep -q BEGIN "/tmp/$name.pem"; then
            echo "не найден сертификат клиента $name в /certs/$name.cer" >&2
            exit 1
        fi
        $CSP/certmgr -inst -store uAddressBook -file "/tmp/$name.pem" >/dev/null
    done

    cat > "$CONF" <<EOF
foreground = yes
debug = info
[signer]
accept = 0.0.0.0:8443
connect = 127.0.0.1:8080
cert = $THUMB
requireCert = yes
verifyChain = yes
CAfile = /certs/test-ca-root.cer
verifyPeer = yes
CApath = AddressBook
EOF
    # Два процесса в одном контейнере: если любой упал, контейнер завершается,
    # и Docker перезапускает его целиком.
    /usr/local/bin/signer -container "$SIGN_CONTAINER" &
    SIGNER=$!
    /usr/local/bin/stunnel-msspi "$CONF" &
    STUNNEL=$!
    trap 'kill $SIGNER $STUNNEL 2>/dev/null' TERM INT
    while kill -0 $SIGNER 2>/dev/null && kill -0 $STUNNEL 2>/dev/null; do
        sleep 2
    done
    kill $SIGNER $STUNNEL 2>/dev/null || true
    exit 1
    ;;
client)
    cat > "$CONF" <<EOF
foreground = yes
debug = info
[signer-client]
client = yes
accept = ${ACCEPT:-127.0.0.1:8080}
connect = signer:8443
cert = $THUMB
verifyChain = yes
CAfile = /certs/test-ca-root.cer
checkHost = signer
EOF
    exec /usr/local/bin/stunnel-msspi "$CONF"
    ;;
*)
    echo "ROLE must be signer or client" >&2
    exit 1
    ;;
esac
