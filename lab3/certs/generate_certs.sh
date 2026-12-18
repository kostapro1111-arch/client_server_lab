#!/usr/bin/env bash
# Генерація PKI для mTLS: Root CA, серверний та клієнтський сертифікати.
# Запуск з кореня проєкту:  bash certs/generate_certs.sh
set -euo pipefail

cd "$(dirname "$0")"
DAYS=365

echo "[1/3] Root CA (ca.key, ca.crt)"
openssl req -x509 -newkey rsa:2048 -nodes -keyout ca.key -out ca.crt \
  -days "$DAYS" -subj "/CN=MyRootCA" \
  -addext "basicConstraints=critical,CA:TRUE" \
  -addext "keyUsage=critical,keyCertSign,cRLSign"

echo "[2/3] Сертифікат сервера (SAN: localhost, 127.0.0.1)"
openssl req -newkey rsa:2048 -nodes -keyout server.key -out server.csr -subj "/CN=localhost"
openssl x509 -req -in server.csr -CA ca.crt -CAkey ca.key -CAcreateserial \
  -out server.crt -days "$DAYS" \
  -extfile <(printf "subjectAltName=DNS:localhost,IP:127.0.0.1\nextendedKeyUsage=serverAuth\n")

echo "[3/3] Сертифікат клієнта (CN=dispatcher-agent-01)"
openssl req -newkey rsa:2048 -nodes -keyout client.key -out client.csr -subj "/CN=dispatcher-agent-01"
openssl x509 -req -in client.csr -CA ca.crt -CAkey ca.key -CAcreateserial \
  -out client.crt -days "$DAYS" \
  -extfile <(printf "extendedKeyUsage=clientAuth\n")

rm -f server.csr client.csr ca.srl
chmod 600 ./*.key
echo "Готово. Файли у $(pwd):"
ls -1 ./*.crt ./*.key
