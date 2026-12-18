# Практична робота № 8

## Тема: Асинхронна обробка черг та роздача потокового медіа HLS

**Виконав:** Кочмар Константин, група КН41  
**Модуль:** `media-pipeline` (Go + RabbitMQ + HLS)

---

## Мета роботи

- Асинхронна архітектура на AMQP 0-9-1 / RabbitMQ.
- Producer / Worker з **manual ACK**, **QoS prefetch**, пул горутин.
- **Dead Letter Exchange (DLX)** для невалідних повідомлень.
- Роздача **HLS** (`.m3u8` + `.ts`) через HTTP-сервер на Go + сторінка з `hls.js`.

---

## Інструкція запуску

### 1. RabbitMQ

```bash
docker compose up -d
# UI: http://localhost:15672  (guest / guest)
```

### 2. Worker (термінал 1)

```bash
go mod tidy
go run ./cmd/worker
```

### 3. Producer (термінал 2)

```bash
go run ./cmd/producer
```

У логах worker — обробка 3 валідних задач (ACK) та 2 невалідних (NACK → DLQ).

### 4. HLS HTTP-сервер (термінал 3)

```bash
go run ./cmd/server
```

| URL | Призначення |
|---|---|
| http://localhost:8080/ | Плеєр (hls.js) |
| http://localhost:8080/hls/playlist.m3u8 | Маніфест |
| http://localhost:15672 | RabbitMQ Management |

Каталог `hls/` уже містить згенерований тестовий потік (ffmpeg testsrc).

---

## Структура проєкту

```
Lab_8_Go/
├── docker-compose.yml      # RabbitMQ 3-management
├── model/task.go           # VideoTask
├── cmd/producer/main.go    # публікація задач (+ bad payloads)
├── cmd/worker/main.go      # pool=3, QoS=3, DLX, graceful shutdown
├── cmd/server/main.go      # HLS + static
├── hls/                    # playlist.m3u8 + segment_*.ts
├── static/index.html       # hls.js player
├── Makefile
└── README.md
```

---

## Хід виконання

### Рівень 1 — черги Producer / Worker

- `VideoTask`: `ID`, `Filename`, `Resolution`, `CreatedAt`.
- Durable черга `video_tasks`, publish з `amqp.Persistent`.
- Consume з `autoAck=false`, після обробки `msg.Ack(false)`.

### Рівень 2 — Worker Pool + HLS

- `ch.Qos(3, 0, false)`, 3 горутини, `sync.WaitGroup` + SIGINT/SIGTERM.
- Імітація обробки: `time.Sleep(1s)`.
- HTTP `:8080`:
  - `.m3u8` → `Content-Type: application/vnd.apple.mpegurl`, `Cache-Control: no-cache`
  - `.ts` → `Content-Type: video/MP2T`, `Cache-Control: max-age=3600`
  - `Access-Control-Allow-Origin: *`

### Рівень 3 — DLX + вебплеєр

- Exchange `tasks_dlx` (direct), черга `video_tasks_dlq`, bind `dead_letter`.
- Аргументи основної черги: `x-dead-letter-exchange`, `x-dead-letter-routing-key`.
- Nack при битому JSON або `Resolution` ∉ {360p,480p,720p,1080p}.
- `static/index.html` з CDN `hls.js`.

---

## Фактичний результат (HLS-сервер)

```text
[SERVER] Media streaming server started on http://localhost:8080
[HTTP] HEAD /hls/playlist.m3u8 200 OK Content-Type: application/vnd.apple.mpegurl
[HTTP] HEAD /hls/segment_000.ts 200 OK Content-Type: video/MP2T
```

```bash
$ curl -sI http://localhost:8080/hls/playlist.m3u8
HTTP/1.1 200 OK
Access-Control-Allow-Origin: *
Cache-Control: no-cache
Content-Type: application/vnd.apple.mpegurl
```

```bash
$ curl -sI http://localhost:8080/hls/segment_000.ts
HTTP/1.1 200 OK
Access-Control-Allow-Origin: *
Cache-Control: max-age=3600
Content-Type: video/MP2T
```

### Очікувані логи worker (після producer)

```text
[WORKER] Starting Worker Pool with 3 concurrent goroutines (QoS Prefetch=3)...
[WORKER-1] Received task ID=... Filename="keynote.mp4" Res="1080p"
[WORKER-2] Received task ID=... Filename="intro.mov" Res="720p"
[WORKER-3] Received task ID=bad-task-payload (Malformed payload detected)
[WORKER-3] [ERROR] Unmarshaling failed: ... -> Sending NACK (requeue=false) to DLX
[WORKER-1] [DONE] Task ID=... processed successfully -> Sending ACK
...
[WORKER-?] [ERROR] Unsupported resolution "8K" -> Sending NACK ... to DLX
```

У панелі RabbitMQ: черга `video_tasks_dlq` містить відхилені повідомлення.

---

## Відповіді на контрольні питання

1. **Broker** розв’язує producer і consumer у часі/просторі; HTTP/RPC — синхронний запит-відповідь з блокуванням.
2. **Exchanges:** direct, fanout, topic, headers — різні правила маршрутизації за routing key / headers.
3. При `autoAck=false` без ACK повідомлення повертається в чергу (requeue) після disconnect воркера.
4. **prefetch** обмежує «in-flight» повідомлення на споживача; занадто великий — перевантаження, занадто малий — простої.
5. **DLX** приймає rejected/expired повідомлення; їх можна аналізувати в DLQ без втрати.
6. **HLS:** сегменти + маніфест `.m3u8` (список URI сегментів і метадані).
7. Сегменти незмінні → довгий cache; live playlist оновлюється → `no-cache`.
8. **Worker pool** обмежує concurrency і перевикористання горутин vs. необмежене spawn на кожне повідомлення.

---

## Критерії виконання

| Рівень | Статус |
|---|---|
| **1** — docker-compose RabbitMQ, producer, worker, durable queue, manual ACK | ✅ |
| **2** — QoS + pool 3, HLS server + MIME/CORS, тестові сегменти | ✅ |
| **3** — DLX/DLQ, Nack на bad payload, static player hls.js | ✅ |
