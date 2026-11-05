#!/bin/sh
# Запускается один раз на каждый конец туннеля: создаёт ключ и получает на него
# тестовый сертификат в тестовом УЦ КриптоПро.
#   issue-test-cert.sh signer server   -> сертификат TLS-сервера (serverAuth)
#   issue-test-cert.sh esia-auth client -> сертификат TLS-клиента (clientAuth)
# Тома:
#   /var/opt/cprocsp/keys/root -> gost-tls/keys/<имя>  (ключевой контейнер <имя>)
#   /certs                     -> gost-tls/certs        (сертификаты, секретов нет)
set -eu
NAME=$1
case "$2" in
    server) USAGE=1.3.6.1.5.5.7.3.1 ;;
    client) USAGE=1.3.6.1.5.5.7.3.2 ;;
    *) echo "второй аргумент: server или client" >&2; exit 1 ;;
esac
CSP=/opt/cprocsp/bin/amd64
CA=http://testgost2012.cryptopro.ru/certsrv
CONT="\\\\.\\HDIMAGE\\$NAME"

# Корневой сертификат тестового УЦ: по нему стороны проверяют друг друга.
curl -fsS -m 30 "$CA/certnew.cer?ReqID=CACert&Renewal=-1&Enc=b64" -o /certs/test-ca-root.cer
$CSP/certmgr -inst -store mRoot -file /certs/test-ca-root.cer >/dev/null

# Новый ключ КриптоПро просит «понажимать клавиши» (так он набирает случайность).
# В контейнере клавиатуры нет, поэтому нажатия со случайными паузами
# подаёт скрипт через псевдотерминал. Для боевых ключей так делать нельзя.
keys() {
    sleep 1
    i=0
    while [ $i -lt 600 ]; do
        n=$(head -c 2 /dev/urandom | od -An -tu2 | tr -d ' ')
        printf "\\$(printf '%03o' $((97 + n % 26)))"
        sleep 0.0$((n % 9 + 1))
        i=$((i + 1))
    done
}
keys | script -qfec "stty cols 80 rows 24; $CSP/csptest -keyset -newkeyset -provtype 80 -cont '$CONT' -password ''" /dev/null \
    | tr '\r' '\n' | grep -E 'OK|rror' | uniq

# Запрос сертификата на готовый ключ с нужным назначением.
$CSP/cryptcp -creatcert \
    -rdn "CN=$NAME,O=gost-tls test" \
    -provtype 80 -cont "$CONT" -nokeygen \
    -certusage "$USAGE" \
    -altname "$NAME" \
    -ca "$CA" -silent -pin "" -du \
    -file "/certs/$NAME.cer"

$CSP/certmgr -list -cont "$CONT"
