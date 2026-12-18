# Практична робота № 7

## Тема: Реалізація міжсервісної взаємодії за протоколом gRPC

**Виконав:** Кочмар Константин, група КН41  
**Предметна область:** Media Processing Service (обробка / конвертація медіафайлів)

---

## Мета роботи

- Опанувати RPC та відмінності gRPC від REST API.
- Описати контракт у **Protocol Buffers (proto3)**.
- Згенерувати Go-код через `protoc` + `protoc-gen-go` / `protoc-gen-go-grpc`.
- Реалізувати Unary RPC та **Server Streaming RPC**.
- Unary Interceptor: автентифікація через gRPC Metadata (`x-api-key`) та хронометраж.

---

## Інструкція запуску

### Залежності

- Go 1.22+
- `protoc` (Protocol Buffer Compiler)
- Плагіни: `protoc-gen-go`, `protoc-gen-go-grpc`

```bash
# Плагіни (один раз)
go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.35.2
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1
export PATH="$PATH:$(go env GOPATH)/bin"
```

### Збірка та запуск

```bash
cd Lab_7_gRPC   # або media-service

# Регенерація stubs (якщо змінювали .proto)
make proto
# або:
# protoc --go_out=. --go_opt=paths=source_relative \
#   --go-grpc_out=. --go-grpc_opt=paths=source_relative \
#   proto/media.proto

go mod tidy

# Термінал 1 — сервер
go run ./cmd/server

# Термінал 2 — клієнт
go run ./cmd/client
```

API-ключ для метаданих: **`secret-media-token`** (заголовок `x-api-key`).

Перевірка через `grpcurl` (опційно):

```bash
grpcurl -plaintext -H 'x-api-key: secret-media-token' \
  -d '{"client_id":"cli","filename":"a.mov","target_format":4,"quality_level":80}' \
  localhost:50051 media.MediaService/SubmitJob
```

---

## Структура проєкту

```
Lab_7_gRPC/
├── proto/
│   ├── media.proto          # Контракт (proto3)
│   ├── media.pb.go          # Згенеровані повідомлення
│   └── media_grpc.pb.go     # Згенерований сервіс / клієнт
├── cmd/
│   ├── server/main.go       # gRPC-сервер + interceptor + streaming
│   └── client/main.go       # CLI-клієнт (auth fail → SubmitJob → stream → status)
├── Makefile
├── go.mod / go.sum
└── README.md
```

---

## Хід виконання

### Рівень 1. Базовий — proto + Unary

**`proto/media.proto`:** enum `MediaFormat`, повідомлення `ProcessMediaRequest`, `JobResponse`, `GetJobStatusRequest`, `JobStatusResponse`, сервіс:

```protobuf
service MediaService {
  rpc SubmitJob(ProcessMediaRequest) returns (JobResponse);
  rpc GetJobStatus(GetJobStatusRequest) returns (JobStatusResponse);
  rpc TrackProgress(GetJobStatusRequest) returns (stream ProgressUpdate);
}
```

**Сервер (`:50051`):**

- `SubmitJob` — UUID, статус `QUEUED`, зберігання в `map` + `sync.RWMutex`.
- `GetJobStatus` — пошук за `job_id` або `codes.NotFound`.

### Рівень 2. Середній — Server Streaming + клієнт

**`TrackProgress`:** стадії 25% → 50% → 75% → 100% з `time.After(300ms)`, `stream.Send()`, оновлення статусу на `COMPLETED`, слухач `stream.Context().Done()`.

**Клієнт:** `grpc.NewClient` + `insecure`, `SubmitJob` → цикл `stream.Recv()` → `GetJobStatus`.

### Рівень 3. Поглиблений — Interceptor + Metadata

Unary interceptor:

1. `metadata.FromIncomingContext` → перевірка `x-api-key == secret-media-token`.
2. Інакше `codes.Unauthenticated`.
3. Лог: Method, Client IP (`peer.FromContext`), Auth, Status, Duration.

Клієнт демонструє виклик **без** ключа (очікуваний `Unauthenticated`) і з валідним ключем.

---

## Фактичний результат виконання

### Клієнт (`go run ./cmd/client`)

```text
=== Media Processing Service CLI Client ===

[Step 1] Attempting RPC call WITHOUT authentication metadata...
[ERROR] Server responded with gRPC error: rpc error: code = Unauthenticated desc = Invalid or missing API key
[INFO] Authentication enforcement verified successfully.

[Step 2] Sending SubmitJob request with valid metadata (x-api-key: secret-media-token)...
[SUCCESS] Job created successfully:
  - Job ID:        4fa8eddd-6e5f-4554-ac06-aca90ad9fd5a
  - Initial State: QUEUED
  - Submitted At:  2026-12-18 18:52:51

[Step 3] Subscribing to Server Streaming: TrackProgress...
  [25%] Demuxing input stream
  [50%] Encoding video frames
  [75%] Remuxing audio and headers
  [100%] Process completed successfully

[Step 4] Checking final job status via GetJobStatus RPC...
  - Current Status: COMPLETED
  - Progress:       100%
  - Completed At:   2026-12-18 18:52:53

=== Processing pipeline finished successfully ===
```

### Сервер (`go run ./cmd/server`)

```text
[SERVER] Starting Media Processing gRPC service on :50051...
[INTERCEPTOR] Unary call Method=/media.MediaService/SubmitJob Client=127.0.0.1:38462 Auth=REJECTED Status=Unauthenticated Duration=3.69µs
[STORAGE] Job registered: ID=4fa8eddd-6e5f-4554-ac06-aca90ad9fd5a Filename=input_video.mov TargetFormat=MEDIA_FORMAT_MP4 Status=QUEUED
[INTERCEPTOR] Unary call Method=/media.MediaService/SubmitJob Client=127.0.0.1:38462 Auth=SUCCESS Status=OK Duration=23.819µs
[STREAM] Client connected to track progress for JobID=4fa8eddd-6e5f-4554-ac06-aca90ad9fd5a
[STREAM] JobID=... -> Sent stage "Demuxing input stream" (25%)
[STREAM] JobID=... -> Sent stage "Encoding video frames" (50%)
[STREAM] JobID=... -> Sent stage "Remuxing audio and headers" (75%)
[STREAM] JobID=... -> Sent stage "Process completed successfully" (100%)
[STREAM] Progress tracking finished for JobID=...
[INTERCEPTOR] Unary call Method=/media.MediaService/GetJobStatus Client=127.0.0.1:38462 Auth=SUCCESS Status=OK Duration=5.339µs
```

---

## Відповіді на контрольні питання

1. **gRPC vs REST:** gRPC — виклик процедур, бінарний Protobuf, HTTP/2, стрімінг; REST — ресурси, JSON, зазвичай HTTP/1.1 request/response.
2. **Field numbers** — ідентифікатори полів у бінарному кодуванні; зміна ламає сумісність зі старими клієнтами/серверами.
3. **enum** у proto3 має значення `0` як default («не задано»); скаляри — базові типи без іменованих констант.
4. **Чотири типи RPC:** Unary, Server streaming, Client streaming, Bidirectional. Server streaming — прогрес довгої задачі, логи, підписки.
5. Помилки через `status.Error(codes.*, msg)` / `status.Errorf` — стандартизовані коди (`NotFound`, `Unauthenticated`…), а не «сирі» рядки в payload.
6. **Metadata** — пари ключ-значення в HTTP/2 headers (на кшталт `x-api-key`).
7. **Unary Interceptor** — middleware навколо handler: auth, metrics, logging до/після виклику.
8. **`stream.Context().Done()`** — клієнт відключився або скасував запит; без перевірки горутина/цикл «висять» і витрачають ресурси.

---

## Критерії виконання

| Рівень | Статус |
|---|---|
| **1** — proto, protoc, SubmitJob / GetJobStatus, in-memory store | ✅ |
| **2** — TrackProgress (stream), CLI-клієнт | ✅ |
| **3** — Unary interceptor (x-api-key + timing), негативний сценарій auth | ✅ |
