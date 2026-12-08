# db-1 — сервис поиска и бронирования номеров в сети отелей

Домашнее задание №1 по курсу «Базы данных».

В репозитории: схема БД для PostgreSQL, миграции, описание REST API и
реализация CRUD-рутов на Go. Предметная область — сайт/приложение по
нахождению и бронированию номеров в сети отелей.

Стек: PostgreSQL, язык Go (стандартная библиотека `net/http` + драйвер
`pgx/v5`), протокол клиент-серверного взаимодействия — REST.

## Использованные требования

### Функциональные требования

- Пользователь может найти отель по названию, городу, оценкам, наличию
  номеров в указанные даты, цене самого дешёвого номера.
- Пользователь может изучить карточку отеля: название, адрес,
  существующие виды номеров.
- Пользователь может посмотреть, сколько и какие виды номеров доступны в
  отеле на указанную дату, и увидеть стоимость номера определённого типа на
  свою дату. Стоимость номера меняется раз в день и не чаще.
- Пользователь может забронировать номер на сайте. Одна бронь может
  включать один и более номеров. Оплата — наличными по прибытии, поэтому
  платёжная сущность не моделируется.
- Пользователь может просмотреть свои брони и отменить бронь.
- Нельзя принять новую бронь, если этот тип номеров закончился в данном
  отеле на эти даты.

### Нефункциональные требования

- Чтение будет чаще записи, нужна большая пропускная способность на чтение.
- Приоритет — скорость поиска и консистентность при бронировании (нельзя
  забронировать одно место дважды).

## Выделенные сущности системы

| Сущность | Таблица | Смысл |
| --- | --- | --- |
| Country | `countries` | страна |
| City | `cities` | город, привязан к стране |
| HotelChain | `hotel_chains` | сеть отелей |
| Hotel | `hotels` | отель сети в городе |
| Amenity | `amenities` | удобство (Wi-Fi, бассейн, …) |
| HotelAmenity | `hotel_amenities` | связь M:N «отель — удобство» |
| RoomType | `room_types` | тип (категория) номера |
| Room | `rooms` | конкретный физический номер в отеле |
| RoomRate | `room_rates` | цена типа номера в отеле на дату |
| Guest | `guests` | гость (пользователь сервиса) |
| Booking | `bookings` | бронь |
| BookingRoom | `booking_rooms` | номер в составе брони (1 бронь — N номеров) |
| RoomStay | `room_stays` | календарь занятости: занятый номер на одну ночь |
| HotelReview | `hotel_reviews` | отзыв гостя об отеле |

### ER-диаграмма

```mermaid
erDiagram
    countries ||--o{ cities : "содержит"
    cities ||--o{ hotels : "располагает"
    hotel_chains ||--o{ hotels : "объединяет"
    hotels ||--o{ rooms : "имеет"
    room_types ||--o{ rooms : "типизирует"
    hotels ||--o{ room_rates : "тарифицирует"
    room_types ||--o{ room_rates : "тарифицирует"
    hotels ||--o{ hotel_amenities : "обладает"
    amenities ||--o{ hotel_amenities : "встречается"
    guests ||--o{ bookings : "делает"
    hotels ||--o{ bookings : "принимает"
    bookings ||--o{ booking_rooms : "включает"
    rooms ||--o{ booking_rooms : "бронируется"
    booking_rooms ||--o{ room_stays : "занимает"
    rooms ||--o{ room_stays : "занят в дату"
    hotels ||--o{ hotel_reviews : "получает"
    guests ||--o{ hotel_reviews : "пишет"
    bookings ||--o| hotel_reviews : "подтверждает"

    countries {
        bigint id PK
        text name
        text iso_code
    }
    cities {
        bigint id PK
        bigint country_id FK
        text name
    }
    hotel_chains {
        bigint id PK
        text name
        text website
    }
    hotels {
        bigint id PK
        bigint chain_id FK
        bigint city_id FK
        text name
        text street_line
        text postal_code
        smallint stars
        text description
        numeric rating
        integer reviews_count
        timestamptz created_at
    }
    amenities {
        bigint id PK
        text name
        text category
    }
    hotel_amenities {
        bigint hotel_id PK
        bigint amenity_id PK
    }
    room_types {
        bigint id PK
        text code
        text name
        smallint capacity
        smallint beds
        numeric area_sqm
        text description
    }
    rooms {
        bigint id PK
        bigint hotel_id FK
        bigint room_type_id FK
        text number
        smallint floor
        boolean is_active
    }
    room_rates {
        bigint hotel_id PK
        bigint room_type_id PK
        date rate_date PK
        numeric price
        text currency
    }
    guests {
        bigint id PK
        text email
        text first_name
        text last_name
        text phone
        timestamptz created_at
    }
    bookings {
        bigint id PK
        bigint guest_id FK
        bigint hotel_id FK
        date check_in
        date check_out
        text status
        numeric total_price
        text currency
        timestamptz created_at
        timestamptz cancelled_at
    }
    booking_rooms {
        bigint id PK
        bigint booking_id FK
        bigint room_id FK
        numeric price
    }
    room_stays {
        bigint room_id PK
        date stay_date PK
        bigint booking_room_id FK
    }
    hotel_reviews {
        bigint id PK
        bigint hotel_id FK
        bigint guest_id FK
        bigint booking_id FK
        smallint rating
        text comment
        timestamptz created_at
    }
```

## Какие типы в PostgreSQL имеют атрибуты

| Тип в БД | Где используется | Почему |
| --- | --- | --- |
| `bigint GENERATED ALWAYS AS IDENTITY` | все суррогатные первичные ключи | простой монотонный ключ, 8 байт, не требует расширений (`uuid` + `gen_random_uuid()` тоже допустим, но здесь не нужен) |
| `text` | названия, адреса, описания, email, коды | в PostgreSQL `text` и `varchar(n)` работают одинаково быстро, а `varchar(n)` добавляет лишь лишнюю проверку; длина ограничивается `CHECK`, где это важно |
| `smallint` | `hotels.stars`, `room_types.capacity`, `room_types.beds`, `rooms.floor`, `hotel_reviews.rating` | значения заведомо маленькие, ограничены `CHECK` (1..5, 1..12) |
| `integer` | `hotels.reviews_count` | счётчик отзывов |
| `numeric(12, 2)` | `room_rates.price`, `bookings.total_price`, `booking_rooms.price` | деньги: `numeric` не теряет точность в отличие от `float`/`real` |
| `numeric(3, 2)`, `numeric(5, 2)` | `hotels.rating`, `room_types.area_sqm` | дробные значения с фиксированной точностью |
| `date` | `room_rates.rate_date`, `bookings.check_in`, `bookings.check_out`, `room_stays.stay_date` | календарная дата без времени, нет проблем с часовыми поясами |
| `timestamptz` | `created_at`, `cancelled_at` | момент времени с учётом часового пояса |
| `boolean` | `rooms.is_active` | активен ли номер для продажи |
| `char`-подобные ограничения через `CHECK` | `iso_code`, `currency` | `CHECK (iso_code ~ '^[A-Z]{2}$')`, `CHECK (currency ~ '^[A-Z]{3}$')` |

Составные первичные ключи: `room_rates (hotel_id, room_type_id, rate_date)`,
`room_stays (room_id, stay_date)`, `hotel_amenities (hotel_id, amenity_id)`.

## Нормализация и обоснование избыточности

### Первая нормальная форма (1НФ)

Все атрибуты атомарны, повторяющихся групп и массивов нет:

- адрес отеля разбит на `city_id` (ссылка на справочник городов),
  `street_line` и `postal_code`, а не хранится одной «плоской» строкой;
- удобства отеля вынесены в отдельную таблицу связи `hotel_amenities`,
  а не хранятся списком в поле отеля;
- виды номеров отеля определяются через `rooms` + `room_types`,
  а не перечислением в строке отеля.

### Вторая нормальная форма (2НФ)

Нет частичных зависимостей от составного ключа:

- `room_rates`: `price` и `currency` зависят от всей тройки
  (отель, тип номера, дата), а не от её части;
- `room_stays`: `booking_room_id` определяется парой (номер, дата) целиком;
- `hotel_amenities`: неключевых атрибутов нет вообще.

### Третья нормальная форма (3НФ)

Транзитивных зависимостей нет — справочные данные не дублируются:

- название сети хранится только в `hotel_chains`, а в `hotels` есть лишь
  `chain_id`;
- название города и страны — только в `cities` и `countries`, в `hotels`
  только `city_id`;
- характеристики типа номера (вместимость, площадь, описание) — только в
  `room_types`, в `rooms` только `room_type_id`;
- данные гостя — только в `guests`, в `bookings` только `guest_id`;
- номер и его тип — в `rooms`, в `booking_rooms` только `room_id`.

### Осознанная избыточность и нарушения нормальных форм

Часть данных в схеме денормализована намеренно — ради требования
«чтение чаще записи, приоритет скорости поиска»:

1. **`hotels.rating` и `hotels.reviews_count`** — вычисляются из
   `hotel_reviews`. Дублирование сделано, чтобы поиск и сортировка отелей
   по оценке не выполняли `GROUP BY` по всем отзывам. Консистентность
   обеспечивает триггер `hotel_reviews_rating_trg` на таблице
   `hotel_reviews` (срабатывает на `INSERT/UPDATE/DELETE`), поэтому
   агрегаты верны при любом способе изменения отзывов, включая `psql`.

2. **`room_stays`** — календарь занятости, выводимый из `bookings` и
   `booking_rooms`. Хранится специально:
   - первичный ключ `(room_id, stay_date)` физически запрещает
     забронировать один и тот же номер на одну и ту же ночь — это главный
     механизм консистентности из нефункциональных требований. Параллельная
     транзакция получит ошибку уникальности `23505`, бронь откатится,
     клиент увидит `409 Conflict`;
   - запрос «сколько номеров типа X свободно на дату» превращается в
     `NOT EXISTS` по индексу `room_stays (stay_date)`, без анализа
     диапазонов дат в `bookings`.
   Альтернатива — `EXCLUDE USING gist (room_id WITH =, daterange WITH &&)` —
   потребовала бы расширения `btree_gist` и хранения диапазона дат в
   `booking_rooms`; выбранный вариант проще и не требует расширений.

3. **`bookings.hotel_id`** — выводим из номеров брони
   (`booking_rooms → rooms → hotel_id`). Хранится, чтобы выбирать и
   фильтровать брони по отелю одним индексом и не джойнить три таблицы;
   значение проставляется приложением при создании брони.

4. **`bookings.total_price` и `booking_rooms.price`** — момент брони и
   стоимость фиксируются на дату бронирования. Даже если тарифы
   впоследствии изменятся, сумма в брони остаётся юридически значимой,
   поэтому это не только ускорение чтения, но и снимок (snapshot) данных.
   Дополнительно `total_price` избавляет от агрегата при чтении списка
   броней.

5. **`bookings.check_in` / `check_out`** — бизнес-атрибуты брони, как их
   ввёл пользователь; `room_stays` генерируется из них в той же
   транзакции. Хранятся на уровне брони, потому что даты — свойство самой
   брони, а «ночные» строки нужны только для проверки занятости.

Четвёртая и пятая нормальные формы не нарушены: многозначных зависимостей
нет, связь M:N «отель — удобство» вынесена в отдельную таблицу
`hotel_amenities`.

## Индексы под нагрузку чтения

| Индекс | Зачем |
| --- | --- |
| `hotels (lower(name))` | поиск отеля по названию без учёта регистра |
| `hotels (city_id)` | фильтр по городу |
| `hotels (rating DESC)` | сортировка по оценке |
| `cities (name)` | поиск города |
| `rooms (hotel_id, room_type_id) WHERE is_active` | доступные номера отеля по типам |
| `room_rates (rate_date, price)` | поиск по дате и минимальной цене |
| `bookings (guest_id, created_at DESC)` | «мои брони» |
| `bookings (hotel_id, check_in, check_out)` | брони отеля за период |
| `room_stays (stay_date)` | свободные номера на дату |
| `hotel_reviews (hotel_id, created_at DESC)` | отзывы отеля |

## REST API

Полное описание рутов, входных и выходных JSON — в файле
[`api.txt`](api.txt) в корне проекта.

Кратко (реализовано в коде):

| Метод и путь | Что делает |
| --- | --- |
| `GET /health` | проверка живости сервиса и БД |
| `GET/POST /api/v1/hotel-chains`, `GET/PATCH/PUT/DELETE /api/v1/hotel-chains/{id}` | CRUD сетей отелей |
| `… /api/v1/countries` | CRUD стран |
| `… /api/v1/cities` | CRUD городов |
| `… /api/v1/hotels` | CRUD отелей |
| `… /api/v1/amenities` | CRUD удобств |
| `… /api/v1/room-types` | CRUD типов номеров |
| `… /api/v1/rooms` | CRUD номеров |
| `… /api/v1/guests` | CRUD гостей |
| `… /api/v1/reviews` | CRUD отзывов |
| `POST /api/v1/room-rates`, `GET/PATCH/PUT/DELETE /api/v1/room-rates/{hotel_id}/{room_type_id}/{date}` | CRUD тарифов (составной ключ) |
| `GET/POST /api/v1/hotels/{hotel_id}/amenities`, `DELETE /api/v1/hotels/{hotel_id}/amenities/{amenity_id}` | CRUD связи отель-удобство |
| `GET/POST /api/v1/bookings`, `GET/PATCH/PUT/DELETE /api/v1/bookings/{id}` | CRUD броней (создание — транзакционное) |

Не-CRUD руты (поиск отелей, карточка отеля, доступность на дату, свободные
номера среди всех отелей, брони гостя) спроектированы и описаны в
`api.txt`, но по условию ДЗ не реализованы.

### Обработка ошибок

- `400` — запрос в неверном формате, не прошёл валидацию или нарушает
  ограничения БД (например, нет тарифа на дату);
- `404` — строки с переданным идентификатором нет (для всех рутов, кроме
  `Create`);
- `409` — конфликт уникальности (номер уже занят на эти даты);
- `500` — любая другая ошибка.

Тело ошибки: `{"error": "текст"}`.

## Запуск проекта

### Что нужно установить

1. **Go 1.22 или новее** — проверка: `go version`.
   Роутинг построен на `http.ServeMux` с шаблонами вида `GET /path/{id}`,
   которые появились в Go 1.22.
2. **PostgreSQL 14 или новее** — проверка: `psql --version`.
   Проверки `GENERATED ALWAYS AS IDENTITY` и `CREATE TRIGGER … EXECUTE
   FUNCTION` требуют PostgreSQL 11+.

### Шаги

```bash
# 1. Клонировать репозиторий
git clone https://github.com/Dreamofwhiteking/db-1.git
cd db-1

# 2. Скачать зависимости
go mod download

# 3. Создать пустую базу
createdb -U postgres hotel_booking
#    или: psql -U postgres -c "CREATE DATABASE hotel_booking"
```

```bash
# 4. Применить миграции (создание таблиц + демо-данные)
go run ./cmd/api -migrate-only \
  -db-dsn="postgres://postgres:postgres@localhost:5432/hotel_booking?sslmode=disable"
```

```bash
# 5. Запустить сервер (DSN можно передать флагом …)
go run ./cmd/api \
  -db-dsn="postgres://postgres:postgres@localhost:5432/hotel_booking?sslmode=disable"
# … или переменной окружения
DB_DSN="postgres://postgres:postgres@localhost:5432/hotel_booking?sslmode=disable" go run ./cmd/api
```

```bash
# 6. Проверить, что сервис поднялся
curl http://localhost:8080/health
# {"status":"ok"}
```

Сервер слушает `:8080` (меняется флагом `-addr` или переменной `HTTP_ADDR`).

### То же через Makefile

```bash
make migrate DATABASE="postgres://postgres:postgres@localhost:5432/hotel_booking?sslmode=disable"
make run     DATABASE="postgres://postgres:postgres@localhost:5432/hotel_booking?sslmode=disable"
```

### Альтернативный способ применения миграций

Миграции — обычные SQL-файлы, поэтому их можно применить напрямую:

```bash
psql "postgres://postgres:postgres@localhost:5432/hotel_booking?sslmode=disable" \
     -f migrations/000001_init.up.sql \
     -f migrations/000002_seed_demo_data.up.sql
```

Именование файлов совместимо с CLI
[golang-migrate](https://github.com/golang-migrate/migrate), так что можно
пользоваться и им:

```bash
migrate -database="postgres://postgres:postgres@localhost:5432/hotel_booking?sslmode=disable" \
        -path=./migrations up
```

### Флаги и переменные окружения

| Флаг | Переменная | По умолчанию | Смысл |
| --- | --- | --- | --- |
| `-db-dsn` | `DB_DSN` (или `DATABASE_URL`) | — (обязательно) | DSN подключения к БД |
| `-addr` | `HTTP_ADDR` | `:8080` | адрес http-сервера |
| `-db-max-conns` | `DB_MAX_CONNS` | `10` | размер пула соединений |
| `-migrate` | `MIGRATE` | `false` | применить миграции и запустить сервер |
| `-migrate-only` | `MIGRATE_ONLY` | `false` | применить миграции и выйти |
| `-migrate-down` | `MIGRATE_DOWN` | `false` | откатить последнюю миграцию |

### Откат миграций

```bash
go run ./cmd/api -migrate-down -db-dsn="postgres://postgres:postgres@localhost:5432/hotel_booking?sslmode=disable"
```

(`-migrate-down` откатывает одну последнюю миграцию; команду можно
повторить.)

### Демо-данные

Миграция `000002_seed_demo_data` добавляет 5 отелей в 4 городах, 4 типа
номеров, 26 номеров, тарифы на 90 дней вперёд, двух гостей и несколько
отзывов. Этого достаточно, чтобы сразу проверить руты:

```bash
curl http://localhost:8080/api/v1/hotels
curl http://localhost:8080/api/v1/room-rates/1/2/$(date -d "+7 days" +%F)

# создать бронь
curl -X POST http://localhost:8080/api/v1/bookings \
  -H "Content-Type: application/json" \
  -d '{"guest_id":1,"hotel_id":1,"check_in":"2026-12-20","check_out":"2026-12-22","room_ids":[5]}'

# отменить бронь
curl -X PATCH http://localhost:8080/api/v1/bookings/1 \
  -H "Content-Type: application/json" \
  -d '{"status":"cancelled"}'
```

## Структура проекта

```
.
├── api/
│   └── routes.go                  # маршруты и middleware
├── cmd/
│   └── api/
│       └── main.go                # точка входа: флаги, миграции, http-сервер
├── internal/
│   ├── config/config.go           # конфигурация из флагов и переменных окружения
│   ├── domain/                    # доменные модели и тип Date
│   ├── handlers/                  # http-слой: CRUD, валидация, коды ошибок
│   ├── migrator/                  # встроенный мигратор SQL-файлов
│   └── repository/                # доступ к данным
├── migrations/                    # SQL-миграции (up/down) + embed.go
├── pkg/postgres/postgres.go       # пул соединений pgx
├── Makefile
├── api.txt                        # полное описание REST API
├── go.mod
└── go.sum
```

### Как устроен CRUD

Все простые сущности обслуживает один generic-тип
`handlers.Resource[T]` (`internal/handlers/crud.go`) поверх
`repository.Entity[T]` (`internal/repository/entity.go`): в описании
сущности заданы колонки для `SELECT/INSERT/UPDATE` и функция разбора
строки. За счёт этого `Create/Read/Update/Delete` для 9 таблиц — это
несколько десятков строк, а не копипаста.

Специфичные сущности реализованы отдельно:

- `bookings` — создание брони в одной транзакции (проверка номеров,
  расчёт стоимости по тарифам, вставка `booking_rooms` и `room_stays`),
  отмена освобождает занятые ночи;
- `room-rates` — составной первичный ключ в адресе ресурса;
- `hotel-amenities` — связь M:N.

### Про консистентность бронирования

`room_stays` содержит по строке на каждую занятую ночь, первичный ключ
`(room_id, stay_date)` не даёт занять один и тот же номер дважды. Если два
запроса одновременно попытаются забронировать один номер на одну дату,
один из них получит ошибку уникальности, транзакция откатится, и клиент
получит `409 Conflict` вместо «двойной» брони.
