# db-1 — поиск и бронирование номеров в сети отелей

Домашнее задание №1 по курсу «Базы данных»: схема PostgreSQL, REST API и CRUD-руты на Go.
Стек: PostgreSQL, Go (`net/http` + `pgx/v5`), REST.

## Требования

Функциональные:

- поиск отеля по названию, городу, оценке, наличию номеров на даты и цене самого дешёвого номера;
- карточка отеля: название, адрес, существующие виды номеров;
- доступные виды номеров и их стоимость на дату (цена меняется раз в день и не чаще);
- бронирование: одна бронь может включать один и более номеров, оплата по прибытии;
- просмотр и отмена своих броней;
- нельзя забронировать номер, если на эти даты мест не осталось.

Нефункциональные: чтение чаще записи; приоритет — скорость поиска и консистентность бронирования (номер нельзя занять дважды).

## Сущности

| Сущность | Таблица |
| --- | --- |
| Country | `countries` |
| City | `cities` |
| HotelChain | `hotel_chains` |
| Hotel | `hotels` |
| Amenity, HotelAmenity | `amenities`, `hotel_amenities` |
| RoomType | `room_types` |
| Room | `rooms` |
| RoomRate | `room_rates` |
| Guest | `guests` |
| Booking | `bookings` |
| BookingRoom | `booking_rooms` |
| RoomStay | `room_stays` |
| HotelReview | `hotel_reviews` |

```mermaid
erDiagram
    countries ||--o{ cities : ""
    cities ||--o{ hotels : ""
    hotel_chains ||--o{ hotels : ""
    hotels ||--o{ rooms : ""
    room_types ||--o{ rooms : ""
    hotels ||--o{ room_rates : ""
    room_types ||--o{ room_rates : ""
    hotels ||--o{ hotel_amenities : ""
    amenities ||--o{ hotel_amenities : ""
    guests ||--o{ bookings : ""
    hotels ||--o{ bookings : ""
    bookings ||--o{ booking_rooms : ""
    rooms ||--o{ booking_rooms : ""
    booking_rooms ||--o{ room_stays : ""
    rooms ||--o{ room_stays : ""
    hotels ||--o{ hotel_reviews : ""
    guests ||--o{ hotel_reviews : ""
    bookings ||--o| hotel_reviews : ""
```

Составные ключи: `room_rates (hotel_id, room_type_id, rate_date)`,
`room_stays (room_id, stay_date)`, `hotel_amenities (hotel_id, amenity_id)`.

## Типы атрибутов

| Тип | Где |
| --- | --- |
| `bigint GENERATED ALWAYS AS IDENTITY` | суррогатные первичные ключи |
| `text` + `CHECK` | названия, адреса, описания, email, коды (`iso_code`, `currency`) |
| `smallint` | `stars`, `capacity`, `beds`, `floor`, `rating` отзыва |
| `numeric(12,2)` | деньги: `room_rates.price`, `booking_rooms.price`, `bookings.total_price` |
| `numeric(3,2)`, `numeric(5,2)` | `hotels.rating`, `room_types.area_sqm` |
| `date` | `rate_date`, `check_in`, `check_out`, `stay_date` |
| `timestamptz` | `created_at`, `cancelled_at` |
| `boolean` | `rooms.is_active` |

## Нормализация

- **1НФ**: адрес разбит на `city_id` + `street_line` + `postal_code`, удобства вынесены в `hotel_amenities`, виды номеров — в `rooms`/`room_types`.
- **2НФ**: в `room_rates` и `room_stays` нет зависимостей от части составного ключа.
- **3НФ**: справочники не дублируются — сеть только в `hotel_chains`, город и страна только в `cities`/`countries`, характеристики типа номера только в `room_types`, данные гостя только в `guests`.

Осознанная избыточность (обоснование — требование «чтение чаще записи»):

- `hotels.rating`, `hotels.reviews_count` — агрегаты по отзывам, чтобы поиск и сортировка не делали `GROUP BY`; согласованность держит триггер `hotel_reviews_rating_trg`.
- `room_stays` — календарь занятости: PK `(room_id, stay_date)` запрещает занять номер дважды (параллельная транзакция получает `23505` → `409`), а запрос свободных номеров на дату не разбирает диапазоны в `bookings`.
- `bookings.hotel_id` — выводим из номеров брони; хранится для фильтра по отелю без трёх join'ов.
- `bookings.total_price`, `booking_rooms.price` — снимок стоимости на момент брони, плюс экономия на агрегатах при чтении.

4НФ и 5НФ не нарушены: многозначных зависимостей нет, M:N вынесена в `hotel_amenities`.

## Индексы

`hotels (lower(name))`, `hotels (city_id)`, `hotels (rating DESC)`, `cities (name)`, `rooms (hotel_id, room_type_id) WHERE is_active`, `room_rates (rate_date, price)`, `bookings (guest_id, created_at DESC)`, `bookings (hotel_id, check_in, check_out)`, `room_stays (stay_date)`, `hotel_reviews (hotel_id, created_at DESC)`.

## REST API

Полное описание — в [`api.txt`](api.txt).

| Метод и путь | Назначение |
| --- | --- |
| `GET /health` | проверка сервиса и БД |
| `GET/POST /api/v1/{hotel-chains,cities,countries,hotels,amenities,room-types,rooms,guests,reviews}` | список и создание |
| `GET/PATCH/PUT/DELETE /api/v1/.../{id}` | чтение, частичное изменение, удаление |
| `POST /api/v1/room-rates`, `GET/PATCH/PUT/DELETE /api/v1/room-rates/{hotel_id}/{room_type_id}/{date}` | тарифы (составной ключ) |
| `GET/POST /api/v1/hotels/{hotel_id}/amenities`, `DELETE .../amenities/{amenity_id}` | связь отель-удобство |
| `GET/POST /api/v1/bookings`, `GET/PATCH/PUT/DELETE /api/v1/bookings/{id}` | брони |

Коды: `404` — строки нет, `400` — неверный формат или ограничения, `409` — конфликт уникальности, `500` — прочее. Ошибка: `{"error": "..."}`.
Не-CRUD руты (поиск, карточка отеля, доступность) описаны в `api.txt`, но по условию ДЗ не реализованы.

## Запуск

Нужны Go 1.22+ и PostgreSQL 14+.

```bash
git clone https://github.com/Dreamofwhiteking/db-1.git
cd db-1
go mod download
createdb -U postgres hotel_booking

go run ./cmd/api -migrate-only \
  -db-dsn="postgres://postgres:postgres@localhost:5432/hotel_booking?sslmode=disable"

go run ./cmd/api \
  -db-dsn="postgres://postgres:postgres@localhost:5432/hotel_booking?sslmode=disable"
```

DSN можно передать переменной окружения вместо флага:

```bash
DB_DSN="postgres://postgres:postgres@localhost:5432/hotel_booking?sslmode=disable" go run ./cmd/api
curl http://localhost:8080/health
```

Через Makefile: `make migrate` и `make run` (DSN в переменной `DATABASE`).

Миграции — обычные SQL-файлы, их можно применить и напрямую:

```bash
psql "$DB_DSN" -f migrations/000001_init.up.sql -f migrations/000002_seed_demo_data.up.sql
```

Именование совместимо с `golang-migrate`, поэтому работает и он:

```bash
migrate -database="$DB_DSN" -path=./migrations up
```

| Флаг | Переменная | По умолчанию |
| --- | --- | --- |
| `-db-dsn` | `DB_DSN` / `DATABASE_URL` | — (обязателен) |
| `-addr` | `HTTP_ADDR` | `:8080` |
| `-db-max-conns` | `DB_MAX_CONNS` | `10` |
| `-migrate` / `-migrate-only` | `MIGRATE` / `MIGRATE_ONLY` | `false` |
| `-migrate-down` | `MIGRATE_DOWN` | `false` |

Миграция `000002_seed_demo_data` добавляет 5 отелей, 26 номеров, тарифы на 90 дней, гостей и отзывы.

```bash
curl http://localhost:8080/api/v1/hotels

curl -X POST http://localhost:8080/api/v1/bookings \
  -H "Content-Type: application/json" \
  -d '{"guest_id":1,"hotel_id":1,"check_in":"2026-12-20","check_out":"2026-12-22","room_ids":[5]}'

curl -X PATCH http://localhost:8080/api/v1/bookings/1 \
  -H "Content-Type: application/json" -d '{"status":"cancelled"}'
```

## Структура

```
api/routes.go                маршруты и middleware
cmd/api/main.go              флаги, миграции, http-сервер
internal/config              конфигурация (флаги + env)
internal/domain              модели, тип Date
internal/handlers            CRUD, валидация, коды ошибок
internal/migrator            встроенный мигратор SQL-файлов
internal/repository          доступ к данным
migrations/                  SQL-миграции + embed.go
pkg/postgres                 пул соединений pgx
```
