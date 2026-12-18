# Практична робота № 3 — Secure Alert Gateway (mTLS + SMTP)

**Виконав:** Кочмар Константин, група КН-41
**Тема:** Налаштування захищеного каналу mTLS та протокол SMTP
**Мова / версія:** Go 1.22+ (лише стандартна бібліотека)

Консольний шлюз критичних сповіщень: mTLS-сервер приймає аварійні повідомлення лише від клієнтів із сертифікатом,
підписаним спільним Root CA, витягує особу клієнта з X.509-сертифіката (Zero Trust) і надсилає черговому інженеру
HTML-лист із вкладеним звітом `incident_report.log`.

## Структура проєкту

```
.
├── certs/
│   ├── generate_certs.sh      # генерація PKI (Linux/macOS/Git Bash)
│   └── generate_certs.ps1     # генерація PKI (Windows PowerShell)
├── client/main.go             # mTLS-клієнт (агент диспетчеризації)
├── server/main.go             # mTLS-сервер + аудит сертифіката + виклик SMTP
├── internal/emailservice/     # SMTP-сервіс: заголовки, MIME multipart, Base64
│   ├── email.go
│   └── email_test.go          # тест структури MIME-листа
├── go.mod
└── README.md
```

## Що реалізовано

| Рівень | Реалізація |
|---|---|
| 1 | PKI (Root CA, server із SAN `localhost`/`127.0.0.1`, client `CN=dispatcher-agent-01`); mTLS-сервер `:8443` з `tls.RequireAndVerifyClientCert`, TLS 1.3; mTLS-клієнт; відхилення клієнтів без сертифіката |
| 2 | Пакет `emailservice` на `net/smtp` (`From`, `To`, `Subject`, `Date`, MIME-заголовки); `SendMail` для простих листів; сервер після прийому алерту шле лист на `duty-engineer@internal.net` з текстом інциденту та часом |
| 3 | Аудит через `ConnectionState().PeerCertificates[0]` (CN, серійний номер, термін дії) у логу й листі; `multipart/mixed`: HTML-таблиця з червоним індикатором + вкладення `incident_report.log` (Base64, рядки по 76 символів) |

Додатково: захист від header injection (`stripCRLF`), `Subject` кодується RFC 2047, HTML-екранування вмісту алерту,
обмеження розміру повідомлення, таймаути з'єднання, обробка кожного клієнта в окремій goroutine, опційна PLAIN-автентифікація
для зовнішніх SMTP (`SMTP_USER` / `SMTP_PASS`). `smtp.SendMail` автоматично вмикає STARTTLS, якщо сервер його підтримує.

## Запуск

### 1. Вимоги
Go ≥ 1.22, `openssl`, Mailpit (або Docker).

### 2. Генерація сертифікатів
```bash
bash certs/generate_certs.sh          # Linux / macOS / Git Bash
# або у Windows PowerShell:
powershell -ExecutionPolicy Bypass -File certs\generate_certs.ps1
```

### 3. SMTP-емулятор Mailpit
```bash
docker run -d --name mailpit -p 1025:1025 -p 8025:8025 axllent/mailpit
```
Веб-інтерфейс: <http://localhost:8025>

### 4. Сервер (термінал 1)
```bash
go run ./server
```
Параметри: `-listen :8443`, `-smtp 127.0.0.1:1025`, `-from`, `-to`, `-certs certs`
(або змінні `SMTP_ADDR`, `SMTP_FROM`, `SMTP_TO`, `SMTP_USER`, `SMTP_PASS`).

### 5. Клієнт (термінал 2)
```bash
go run ./client
# власне повідомлення:
go run ./client -msg "CRITICAL_ERROR: Power substation 12 offline"
```

### 6. Перевірка відхилення неавторизованого доступу
```bash
# без клієнтського сертифіката
openssl s_client -connect localhost:8443 -CAfile certs/ca.crt
curl -k https://localhost:8443
```
Очікується `alert certificate required` / `bad certificate`, а у логу сервера — `tls: client didn't provide a certificate`.

### 7. Тести
```bash
go vet ./... && go test ./...
```

## Приклад виведення

Сервер:
```
=== Захищений шлюз критичних сповіщень (mTLS: 8443, SMTP Target: 1025) ===
[СЕРВЕР] Пул CA завантажено: ca.crt (1 сертифікат)
[СЕРВЕР] Слухач mTLS відкрито на порту :8443
[ПІДКЛЮЧЕННЯ] Встановлено TLS-з'єднання від 127.0.0.1:39002
[АУДИТ ZERO TRUST] Клієнт верифікований: CN=dispatcher-agent-01, Серійний номер=2ACA84..., Дійсний до=2027-12-18
[ПОВІДОМЛЕННЯ] Отримано інцидент: CRITICAL_ERROR: Database connection timeout on node-04
[SMTP] Формування MIME-повідомлення (HTML + вкладення incident_report.log)...
[SMTP] Надсилання email на duty-engineer@internal.net через 127.0.0.1:1025...
[SMTP] ✅ Лист про аварію успішно доставлено до поштового шлюзу!
[ВІДПОВІДЬ] Клієнту надіслано статус: [SERVER]: ALERT PROCESSED AND DISPATCHED
```
Клієнт:
```
[КЛІЄНТ] mTLS-рукостискання успішне. Використано протокол TLS 1.3
[КЛІЄНТ] Відповідь від сервера: [SERVER]: ALERT RECEIVED AND VERIFIED.
[КЛІЄНТ] Відповідь від сервера: [SERVER]: ALERT PROCESSED AND DISPATCHED
[КЛІЄНТ] Сесію успішно завершено.
```

## Скриншоти

> Зробіть скриншоти, покладіть у папку `docs/` і розкоментуйте рядки нижче.

1. `docs/01-certs.png` — результат `generate_certs.sh`
2. `docs/02-server-client.png` — консолі сервера й клієнта
3. `docs/03-unauthorized.png` — відхилення клієнта без сертифіката
4. `docs/04-mailpit-html.png` — HTML-лист у Mailpit
5. `docs/05-mailpit-attachment.png` — вкладення `incident_report.log`

<!--
![certs](docs/01-certs.png)
![server+client](docs/02-server-client.png)
![unauthorized](docs/03-unauthorized.png)
![mailpit html](docs/04-mailpit-html.png)
![mailpit attachment](docs/05-mailpit-attachment.png)
-->

## Відповіді на контрольні питання (коротко)

1. **TLS vs mTLS.** У TLS сертифікат пред'являє лише сервер; в mTLS сервер ще надсилає `CertificateRequest`, клієнт відповідає своїм сертифікатом і доказом володіння ключем (`CertificateVerify`).
2. **`RequireAndVerifyClientCert`.** Сервер обов'язково вимагає клієнтський сертифікат і перевіряє його ланцюжок до `ClientCAs`; без валідного сертифіката рукостискання завершується помилкою.
3. **Чому mTLS у Zero Trust.** Автентифікація на транспортному рівні, приватний ключ не передається мережею, не можна вкрасти з логів/заголовків, сертифікати мають термін дії й відкликаються, ідентичність криптографічно підтверджена.
4. **SAN.** Містить DNS/IP, для яких дійсний сертифікат. CN неоднозначний і застарів (RFC 6125/2818), тому Go (з 1.15) та браузери перевіряють лише SAN.
5. **STARTTLS vs SSL/TLS.** STARTTLS (587): з'єднання починається відкритим, потім командою `STARTTLS` апгрейдиться до TLS. SMTPS (465): TLS з першого байта (implicit TLS).
6. **MIME multipart.** `Content-Type: multipart/mixed; boundary=X` — тіло складається з частин, кожна має свої заголовки; `--X` відкриває частину, `--X--` закриває лист. Boundary не повинен траплятися у вмісті частин.
7. **Base64.** SMTP історично 7-бітний текстовий протокол із рядками до 998 символів; бінарні дані кодуються у безпечний ASCII (+33% розміру).
8. **Mailpit/MailHog.** Листи нікуди реально не йдуть, не потрібні акаунти й паролі, видно HTML/вкладення/заголовки, зручно для CI та автотестів.
