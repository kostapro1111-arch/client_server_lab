# Практична робота № 6

**Тема:** Валідація вхідних даних та обробка запитів у NestJS
**Дисципліна:** Розробка web-застосувань
**Виконав:** Студент Кочмар Константин КН-41
**Варіант:** 5 — Онлайн-аптека (`/medicines`)
**Рівень виконання:** Рівень 3 (Просунутий)

---

## 1. Мета роботи

- Опанувати конвеєр обробки запитів NestJS (Request Pipeline): Middleware → Guards → Interceptors → Pipes → Route Handler → Exception Filters.
- Реалізувати декларативну валідацію DTO за допомогою `class-validator` та `class-transformer`.
- Налаштувати глобальний `ValidationPipe` (`whitelist`, `forbidNonWhitelisted`, `transform`).
- Створити власний пайп (`TrimPipe`), middleware логування, глобальний фільтр виключень та інтерцептор вимірювання часу.

## 2. Технічне забезпечення та структура проєкту

**Використані інструменти:** Windows 10/11, Visual Studio Code (REST Client), Node.js 18+, npm, NestJS 11, `class-validator`, `class-transformer`, Git, GitHub.

**Правила валідації варіанта 5:**

| Поле | Правила |
|---|---|
| `title` | `@IsString()`, `@IsNotEmpty()`, `@MaxLength(100)` |
| `price` | `@IsNumber({ maxDecimalPlaces: 2 })`, `@IsPositive()` |
| `dosageMg` | `@IsNumber()`, `@IsPositive()` |
| `isPrescriptionRequired` | `@IsBoolean()` |
| `expirationDate` | `@IsDateString()` |

**Структура каталогу (нове відносно Lab-05 позначено ★):**

```text
Lab-06/
├── src/
│   ├── common/                                    ★
│   │   ├── filters/http-exception.filter.ts       # GlobalExceptionFilter
│   │   ├── interceptors/timing.interceptor.ts     # TimingInterceptor
│   │   ├── middleware/http-logger.middleware.ts   # HttpLoggingMiddleware
│   │   └── pipes/trim.pipe.ts                     # TrimPipe
│   ├── medicines/
│   │   ├── dto/
│   │   │   ├── create-medicine.dto.ts             # + декоратори class-validator
│   │   │   ├── update-medicine.dto.ts             # + @IsOptional
│   │   │   └── find-medicines-query.dto.ts        ★ валідація query (search, limit)
│   │   └── ...
│   ├── orders/dto/create-order.dto.ts             # + декоратори class-validator
│   ├── shared/ ...
│   ├── app.module.ts                              # implements NestModule
│   └── main.ts                                    # глобальні pipes, filter, interceptor
├── screenshots/
│   ├── console-logs.png                           # логи HttpLoggingMiddleware
│   └── validation-400.png                         # відповідь 400 від фільтра
├── requests.http
├── package.json
└── README.md
```

## 3. Хід виконання роботи

### Рівень 1. Базовий: class-validator та валідація DTO

**1.1. Встановлення залежностей**

```bash
npm i class-validator class-transformer
```

**1.2. Глобальний `ValidationPipe` (`main.ts`)**

```ts
app.useGlobalPipes(
  new TrimPipe(),
  new ValidationPipe({
    whitelist: true,            // прибирає поля, яких немає в DTO
    forbidNonWhitelisted: true, // замість прибирання повертає 400
    transform: true,            // plain-об'єкт -> екземпляр DTO, рядки -> числа
  }),
);
```

Порядок важливий: спочатку `TrimPipe` очищає рядки, потім `ValidationPipe` перевіряє вже очищені дані.

**1.3. DTO з валідацією**

```ts
export class CreateMedicineDto {
  @IsString() @IsNotEmpty() @MaxLength(100)
  readonly title: string;

  @IsNumber({ maxDecimalPlaces: 2 }) @IsPositive()
  readonly price: number;

  @IsNumber() @IsPositive()
  readonly dosageMg: number;

  @IsBoolean()
  readonly isPrescriptionRequired: boolean;

  @IsDateString()
  readonly expirationDate: string;
}
```

`UpdateMedicineDto` має ті самі правила, але кожне поле додатково позначено `@IsOptional()`.

**Додаткові зміни, яких вимагає глобальний `ValidationPipe`:**
- `CreateOrderDto` (з Lab-05) теж отримав декоратори (`@IsString`, `@IsInt`, `@IsPositive`, `@IsEmail`). Без них `whitelist` вважає всі поля неописаними, і `forbidNonWhitelisted` відхиляв би будь-яке замовлення.
- Для `?search=` та `?limit=` створено `FindMedicinesQueryDto`, де `@Type(() => Number)` + `@IsInt()` + `@Min(0)` перетворюють і перевіряють `limit`. Ручну перевірку з сервісу прибрано, її тепер робить пайп.

### Рівень 2. Custom Pipe та Middleware

**2.1. `TrimPipe`** (`common/pipes/trim.pipe.ts`) реалізує `PipeTransform`: для рядка робить `.trim()`, для об'єкта й масиву рекурсивно обходить усі значення, решту типів повертає без змін. Підключений глобально.

```ts
private trim(value: unknown): unknown {
  if (typeof value === 'string') return value.trim();
  if (Array.isArray(value)) return value.map((item) => this.trim(item));
  if (this.isPlainObject(value)) {
    return Object.fromEntries(
      Object.entries(value).map(([key, item]) => [key, this.trim(item)]),
    );
  }
  return value;
}
```

**2.2. `HttpLoggingMiddleware`** (`common/middleware/http-logger.middleware.ts`) запам'ятовує час початку, а в обробнику `res.on('finish')` рахує тривалість і пише лог через `Logger('HTTP')`. Реєстрація в `AppModule`:

```ts
export class AppModule implements NestModule {
  configure(consumer: MiddlewareConsumer): void {
    consumer.apply(HttpLoggingMiddleware).forRoutes('*');
  }
}
```

### Рівень 3. Exception Filter, Interceptor, тестування

**3.1. `GlobalExceptionFilter`** (`@Catch(HttpException)`) бере `Request`/`Response` через `host.switchToHttp()` і повертає єдиний формат:

```json
{
  "success": false,
  "statusCode": 400,
  "timestamp": "2026-11-30T00:32:23.079Z",
  "path": "/medicines",
  "method": "POST",
  "error": "Bad Request",
  "message": ["property hackerField should not exist"]
}
```

Реєстрація: `app.useGlobalFilters(new GlobalExceptionFilter())`.

**3.2. `TimingInterceptor`** фіксує час до виконання, а в операторі RxJS `tap()` додає заголовок `X-Response-Time` і пише лог `[TIMING]`. `tap` не змінює тіло відповіді. Заголовок додається і при успіху (`next`), і при помилці (`error`), тому він є і у відповідях 400/404.

```ts
return next.handle().pipe(tap({ next: finish, error: finish }));
```

Реєстрація: `app.useGlobalInterceptors(new TimingInterceptor())`.

**3.3. Наскрізне тестування (`requests.http`)**

## 4. Результати

**Логи сервера** після виконання тестових запитів (middleware `[HTTP]`, інтерцептор `[TIMING]`, трансформація `limit`):

```text
[Nest] LOG [NestApplication] Nest application successfully started +0ms
[Nest] LOG [TIMING] Маршрут POST /medicines виконано за 3.46ms
[Nest] LOG [HTTP] POST /medicines 201 +7ms [127.0.0.1]
[Nest] LOG [TIMING] Маршрут POST /medicines виконано за 1.30ms
[Nest] LOG [HTTP] POST /medicines 400 +3ms [127.0.0.1]
[Nest] LOG [TIMING] Маршрут POST /medicines виконано за 0.94ms
[Nest] LOG [HTTP] POST /medicines 400 +6ms [127.0.0.1]
[Nest] LOG [MedicinesController] limit = 5 (typeof: number)
[Nest] LOG [TIMING] Маршрут GET /medicines?limit=5 виконано за 0.57ms
[Nest] LOG [HTTP] GET /medicines?limit=5 200 +1ms [127.0.0.1]
[Nest] LOG [TIMING] Маршрут GET /medicines?limit=abc виконано за 0.53ms
[Nest] LOG [HTTP] GET /medicines?limit=abc 400 +3ms [127.0.0.1]
```

![Логи сервера](screenshots/console-logs.png)

**Результати тестів:**

| № | Сценарій | Результат |
|---|---|---|
| 1 | Валідний `POST /medicines`, `title: "   Парацетамол Форте   "` | **201 Created**, `title` очищено до `"Парацетамол Форте"`, `slug: "paratsetamol-forte"`, заголовок `X-Response-Time: 3.46ms` |
| 2 | У тілі є `"hackerField": "malicious"` | **400**, `property hackerField should not exist` |
| 3 | `price: "abc"`, `dosageMg: -5`, `isPrescriptionRequired: "yes"`, `expirationDate: "вчора"` | **400**, масив із 5 повідомлень в уніфікованому форматі |
| 4 | `GET /medicines?limit=5` | **200**, у лозі `limit = 5 (typeof: number)` |
| 5 | `GET /medicines?limit=abc` | **400**, `limit must be an integer number` |
| 6 | `title` з самих пробілів | **400**, `title should not be empty` (TrimPipe спрацював до валідації) |
| 7 | Спроба передати `"id": "1"` у `POST` | **400**, `property id should not exist` |
| 8 | `PATCH /medicines/1` з `price: -1` | **400**, `price must be a positive number` |
| 9 | `POST /orders` (`quantity: 0`, некоректний email) | **400**, `quantity must be a positive number`, `customerEmail must be an email` |
| 10 | `POST /orders` з неіснуючим `productId` | **404** в уніфікованому форматі |

Відповідь на тест 3 (некоректні типи):

```json
{
  "success": false,
  "statusCode": 400,
  "timestamp": "2026-11-30T00:32:23.099Z",
  "path": "/medicines",
  "method": "POST",
  "error": "Bad Request",
  "message": [
    "price must be a positive number",
    "price must be a number conforming to the specified constraints",
    "dosageMg must be a positive number",
    "isPrescriptionRequired must be a boolean value",
    "expirationDate must be a valid ISO 8601 date string"
  ]
}
```

![Відповідь 400](screenshots/validation-400.png)

## 5. Відповіді на контрольні питання

**1. Черговість проходження запиту крізь Request Pipeline.**
Запит від клієнта надходить у HTTP-сервер (Express) і проходить: **Middleware** → **Guards** (авторизація) → **Interceptors** (частина «до») → **Pipes** (трансформація й валідація параметрів) → **Route Handler** (метод контролера, який викликає сервіс) → **Interceptors** (частина «після», обробка відповіді) → відповідь клієнту. **Exception Filters** спрацьовують лише тоді, коли на будь-якому з цих етапів було кинуто виключення: вони перехоплюють його й формують відповідь про помилку замість звичайної.

**2. Роль `whitelist` та `forbidNonWhitelisted`. Від якої атаки захищають?**
`whitelist: true` автоматично видаляє з тіла запиту всі властивості, яких немає в DTO (без декораторів валідації). `forbidNonWhitelisted: true` робить ще суворіше: замість мовчазного видалення повертає `400 Bad Request` з повідомленням `property X should not exist`. Так сервер захищений від **mass assignment** (over-posting): клієнт не зможе підмінити службові поля (`id`, `role`, `isAdmin`, `price` тощо), передавши їх у тілі. У роботі це видно в тесті 7: спроба передати `"id": "1"` відхиляється.

**3. Що робить `transform: true`? Чому `@Query()`/`@Param()` без нього лишаються рядками?**
Опція перетворює «сирий» JSON-об'єкт на екземпляр класу DTO (з методами й прототипом) і приводить примітивні значення до типів, зазначених у DTO чи в параметрі обробника. Значення з URL (`?limit=5`, `/items/42`) за протоколом HTTP є текстом, тому за замовчуванням NestJS віддає їх як рядки: без `transform` та інформації про тип нічого не перетворює їх на числа. У роботі `@Type(() => Number)` у `FindMedicinesQueryDto` разом із `transform: true` дає `typeof limit === 'number'`.

**4. Middleware vs Interceptor.**
Middleware виконується до маршрутизації, працює на рівні Express (`req`, `res`, `next`) і не знає, який саме обробник буде викликано. Interceptor працює навколо обробника, має доступ до `ExecutionContext` (клас, метод контролера) і до потоку відповіді (RxJS Observable), тому може змінювати результат, додавати заголовки, кешувати, застосовувати timeout. Middleware обирають для наскрізних низькорівневих задач (логування HTTP, CORS, парсинг), Interceptor: коли потрібні контекст обробника або перетворення відповіді (вимірювання часу, серіалізація, кеш).

**5. Інтерфейс `PipeTransform`.**
Клас, що його реалізує, має метод `transform(value, metadata)`. `value`: вхідне значення (тіло, параметр або query). `metadata` (`ArgumentMetadata`) містить `type` (`'body' | 'query' | 'param' | 'custom'`), `metatype` (клас/тип параметра, наприклад DTO) і `data` (ім'я параметра, напр. `'id'`). Метод повертає перетворене значення або кидає виключення (наприклад, `BadRequestException`).

**6. `@Catch(HttpException)` та `host.switchToHttp()`.**
`@Catch(HttpException)` вказує, що фільтр обробляє лише виключення цього типу й нащадків (`NotFoundException`, `BadRequestException`, ...). Інші помилки (наприклад, звичайний `Error`) йдуть до стандартного обробника й повертають 500. `host.switchToHttp()` переводить `ArgumentsHost` у HTTP-контекст, після чого `getRequest<Request>()` та `getResponse<Response>()` повертають об'єкти Express, а далі можна викликати `response.status(...).json(...)`.

**7. `ValidationPipe`, `class-transformer` та `@ValidateNested()`.**
`ValidationPipe` із `transform: true` спершу за допомогою `class-transformer` створює екземпляр DTO з plain-об'єкта, і лише потім `class-validator` його перевіряє. Для вкладених об'єктів потрібні обидва декоратори: `@ValidateNested()` (перевіряти вкладений об'єкт) і `@Type(() => NestedDto)` (щоб `class-transformer` створив екземпляр вкладеного класу). Без `@Type` вкладений об'єкт лишиться plain-об'єктом, і правила не спрацюють. Для масивів додають `{ each: true }`.

**8. Оператор `tap()` у інтерцепторі.**
`next.handle()` повертає Observable із результатом обробника. `tap()` виконує побічний ефект (запис у лог, встановлення заголовка) для кожного значення потоку, але **повертає потік без змін**, тому тіло відповіді не змінюється. У `TimingInterceptor` оператор `tap({ next, error })` викликає функцію, що рахує час і встановлює `X-Response-Time`. На відміну від `map()`, який змінює дані.

## 6. Інструкція із запуску та перевірки

```bash
cd Lab-06
npm install
npm run start:dev     # сервер на http://localhost:3000
```

Для тестування відкрити `requests.http` у VS Code (REST Client) і натискати `Send Request`. Вимоги: Node.js 18+.

## 7. Висновок

У роботі інтегровано повноцінний Request Pipeline. DTO покрито декораторами `class-validator`, глобальний `ValidationPipe` з `whitelist`, `forbidNonWhitelisted` та `transform` блокує некоректні дані й невідомі поля. `TrimPipe` санітизує рядки, `HttpLoggingMiddleware` логує кожен запит із затримкою, `GlobalExceptionFilter` приводить усі помилки до єдиного JSON-формату, а `TimingInterceptor` додає заголовок `X-Response-Time`. Усі сценарії перевірено через `requests.http`.
