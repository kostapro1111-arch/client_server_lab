# Генерація PKI для mTLS (Windows / PowerShell). Потрібен openssl у PATH.
# Запуск з кореня проєкту:  powershell -ExecutionPolicy Bypass -File certs\generate_certs.ps1
$ErrorActionPreference = "Stop"
Set-Location $PSScriptRoot
$days = 365

Write-Host "[1/3] Root CA"
openssl req -x509 -newkey rsa:2048 -nodes -keyout ca.key -out ca.crt -days $days -subj "/CN=MyRootCA" `
  -addext "basicConstraints=critical,CA:TRUE" -addext "keyUsage=critical,keyCertSign,cRLSign"

Write-Host "[2/3] Сертифікат сервера"
openssl req -newkey rsa:2048 -nodes -keyout server.key -out server.csr -subj "/CN=localhost"
"subjectAltName=DNS:localhost,IP:127.0.0.1`nextendedKeyUsage=serverAuth" | Set-Content -Encoding ascii server.ext
openssl x509 -req -in server.csr -CA ca.crt -CAkey ca.key -CAcreateserial -out server.crt -days $days -extfile server.ext

Write-Host "[3/3] Сертифікат клієнта"
openssl req -newkey rsa:2048 -nodes -keyout client.key -out client.csr -subj "/CN=dispatcher-agent-01"
"extendedKeyUsage=clientAuth" | Set-Content -Encoding ascii client.ext
openssl x509 -req -in client.csr -CA ca.crt -CAkey ca.key -CAcreateserial -out client.crt -days $days -extfile client.ext

Remove-Item server.csr, client.csr, server.ext, client.ext, ca.srl -ErrorAction SilentlyContinue
Write-Host "Готово."
