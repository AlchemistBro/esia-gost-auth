# vendor

Сюда кладутся файлы, которые нельзя хранить в репозитории. В Git они не попадают.

- `cryptopro-r2/*.deb` — пакеты КриптоПро CSP 5.0.12000 (R2) для Linux amd64 с
  [cryptopro.ru](https://cryptopro.ru/products/csp/downloads): `lsb-cprocsp-base`,
  `lsb-cprocsp-ca-certs`, `lsb-cprocsp-capilite-64`, `lsb-cprocsp-kc1-64`,
  `lsb-cprocsp-rdr-64`, `cprocsp-curl-64`. Нужна именно R2: пробная лицензия R3
  не разрешает роль TLS-сервера.
- `stunnel-msspi` — бинарник из релиза
  [CryptoPro/stunnel-msspi](https://github.com/CryptoPro/stunnel-msspi/releases)
  `stunnel-5.82-msspi-0.85-linux-amd64.tar.gz`.
