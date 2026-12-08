-- 000002_seed_demo_data.up.sql
-- Демонстрационные данные: сеть отелей, города, номера, тарифы на 90 дней.
-- Нужны, чтобы после миграций проект можно было сразу проверить через curl.

INSERT INTO countries (id, name, iso_code) OVERRIDING SYSTEM VALUE VALUES
    (1, 'Россия', 'RU'),
    (2, 'Казахстан', 'KZ');

INSERT INTO cities (id, country_id, name) OVERRIDING SYSTEM VALUE VALUES
    (1, 1, 'Москва'),
    (2, 1, 'Санкт-Петербург'),
    (3, 1, 'Казань'),
    (4, 2, 'Алматы');

INSERT INTO hotel_chains (id, name, website) OVERRIDING SYSTEM VALUE VALUES
    (1, 'Astoria Hotels', 'https://astoria.example.com'),
    (2, 'Uyut Group', 'https://uyut.example.com');

INSERT INTO hotels (id, chain_id, city_id, name, street_line, postal_code, stars, description) OVERRIDING SYSTEM VALUE VALUES
    (1, 1, 1, 'Астория Москва', 'ул. Тверская, 12', '125009', 5, 'Пятизвёздочный отель в центре Москвы'),
    (2, 1, 2, 'Астория Нева', 'Невский проспект, 45', '191025', 4, 'Вид на Неву и исторический центр'),
    (3, 2, 1, 'Уют Сити', 'ул. Арбат, 8', '119019', 3, 'Бюджетный отель рядом с метро'),
    (4, 2, 3, 'Уют Казань', 'ул. Баумана, 3', '420111', 3, 'Тихий отель в историческом центре Казани'),
    (5, 2, 4, 'Уют Алматы', 'пр. Достык, 105', '050020', 4, 'Отель для деловых поездок');

INSERT INTO amenities (id, name, category) OVERRIDING SYSTEM VALUE VALUES
    (1, 'Бесплатный Wi-Fi', 'интернет'),
    (2, 'Завтрак включён', 'питание'),
    (3, 'Бассейн', 'отдых'),
    (4, 'Спа-центр', 'отдых'),
    (5, 'Парковка', 'сервис'),
    (6, 'Тренажёрный зал', 'отдых');

INSERT INTO hotel_amenities (hotel_id, amenity_id) VALUES
    (1, 1), (1, 2), (1, 3), (1, 4), (1, 5),
    (2, 1), (2, 2), (2, 6),
    (3, 1), (3, 2),
    (4, 1), (4, 5),
    (5, 1), (5, 2), (5, 5), (5, 6);

INSERT INTO room_types (id, code, name, capacity, beds, area_sqm, description) OVERRIDING SYSTEM VALUE VALUES
    (1, 'std_single', 'Стандарт одноместный', 1, 1, 14.00, 'Односпальная кровать'),
    (2, 'std_double', 'Стандарт двухместный', 2, 1, 20.00, 'Двуспальная кровать'),
    (3, 'family', 'Семейный', 4, 3, 32.00, 'Две комнаты, три спальных места'),
    (4, 'suite', 'Люкс', 2, 1, 45.00, 'Отдельная гостиная и спальня');

INSERT INTO rooms (hotel_id, room_type_id, number, floor, is_active) VALUES
    (1, 1, '101', 1, true), (1, 1, '102', 1, true), (1, 1, '103', 1, true),
    (1, 2, '201', 2, true), (1, 2, '202', 2, true), (1, 2, '203', 2, true),
    (1, 3, '301', 3, true), (1, 4, '401', 4, true),
    (2, 1, '11', 1, true), (2, 1, '12', 1, true),
    (2, 2, '21', 2, true), (2, 2, '22', 2, true), (2, 2, '23', 2, true),
    (2, 3, '31', 3, true),
    (3, 1, 'A1', 1, true), (3, 1, 'A2', 1, true),
    (3, 2, 'B1', 2, true), (3, 2, 'B2', 2, true),
    (4, 1, '1', 1, true), (4, 2, '2', 1, true),
    (4, 2, '3', 2, true), (4, 3, '4', 2, true),
    (5, 1, '501', 5, true), (5, 2, '502', 5, true),
    (5, 2, '503', 5, true), (5, 4, '601', 6, true);

-- Тарифы на 90 дней вперёд: базовая цена зависит от звёзд отеля,
-- множитель - от типа номера, в выходные действует наценка 15%.
WITH base AS (
    SELECT h.id AS hotel_id, (1500 * h.stars)::numeric AS base_price
    FROM hotels h
),
mult AS (
    SELECT id AS room_type_id,
           CASE id
               WHEN 1 THEN 1.0
               WHEN 2 THEN 1.3
               WHEN 3 THEN 1.8
               ELSE 2.5
           END AS k
    FROM room_types
)
INSERT INTO room_rates (hotel_id, room_type_id, rate_date, price, currency)
SELECT b.hotel_id,
       m.room_type_id,
       d::date,
       round(b.base_price * m.k *
             CASE WHEN extract(isodow FROM d) IN (5, 6) THEN 1.15 ELSE 1.0 END, 2),
       'RUB'
FROM base b
CROSS JOIN mult m
CROSS JOIN generate_series(current_date, current_date + 89, interval '1 day') AS d;

INSERT INTO guests (id, email, first_name, last_name, phone) OVERRIDING SYSTEM VALUE VALUES
    (1, 'ivan.petrov@example.com', 'Иван', 'Петров', '+79990001122'),
    (2, 'anna.smirnova@example.com', 'Анна', 'Смирнова', '+79990003344');

INSERT INTO hotel_reviews (hotel_id, guest_id, rating, comment) VALUES
    (1, 1, 5, 'Отличный сервис и завтраки'),
    (1, 2, 4, 'Дорого, но качественно'),
    (2, 1, 4, 'Хороший вид из окна'),
    (3, 2, 3, 'Чисто, но шумно'),
    (5, 1, 5, 'Идеально для командировки');

-- Синхронизируем последовательности после вставки явных id.
SELECT setval(pg_get_serial_sequence('countries', 'id'), (SELECT max(id) FROM countries));
SELECT setval(pg_get_serial_sequence('cities', 'id'), (SELECT max(id) FROM cities));
SELECT setval(pg_get_serial_sequence('hotel_chains', 'id'), (SELECT max(id) FROM hotel_chains));
SELECT setval(pg_get_serial_sequence('hotels', 'id'), (SELECT max(id) FROM hotels));
SELECT setval(pg_get_serial_sequence('amenities', 'id'), (SELECT max(id) FROM amenities));
SELECT setval(pg_get_serial_sequence('room_types', 'id'), (SELECT max(id) FROM room_types));
SELECT setval(pg_get_serial_sequence('guests', 'id'), (SELECT max(id) FROM guests));
