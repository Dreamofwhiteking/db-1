-- 000001_init.up.sql
-- Схема БД сервиса поиска и бронирования номеров в сети отелей.
-- Все таблицы создаются в 3 нормальной форме, единственное осознанное
-- дублирование - денормализованные агрегаты hotels.rating / hotels.reviews_count
-- и календарь занятости room_stays (обоснование в README.md).

CREATE TABLE countries (
    id       bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name     text NOT NULL UNIQUE,
    iso_code text NOT NULL UNIQUE CHECK (iso_code ~ '^[A-Z]{2}$')
);

CREATE TABLE cities (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    country_id bigint NOT NULL REFERENCES countries (id) ON DELETE RESTRICT,
    name       text NOT NULL CHECK (length(btrim(name)) > 0),
    CONSTRAINT cities_country_name_unique UNIQUE (country_id, name)
);
CREATE INDEX cities_name_idx ON cities (name);

CREATE TABLE hotel_chains (
    id      bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name    text NOT NULL UNIQUE CHECK (length(btrim(name)) > 0),
    website text
);

CREATE TABLE hotels (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    chain_id      bigint NOT NULL REFERENCES hotel_chains (id) ON DELETE RESTRICT,
    city_id       bigint NOT NULL REFERENCES cities (id) ON DELETE RESTRICT,
    name          text NOT NULL CHECK (length(btrim(name)) > 0),
    street_line   text NOT NULL CHECK (length(btrim(street_line)) > 0),
    postal_code   text,
    stars         smallint NOT NULL CHECK (stars BETWEEN 1 AND 5),
    description   text,
    rating        numeric(3, 2) NOT NULL DEFAULT 0 CHECK (rating BETWEEN 0 AND 5),
    reviews_count integer NOT NULL DEFAULT 0 CHECK (reviews_count >= 0),
    created_at    timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT hotels_city_name_unique UNIQUE (city_id, name)
);
CREATE INDEX hotels_name_idx ON hotels (lower(name));
CREATE INDEX hotels_city_idx ON hotels (city_id);
CREATE INDEX hotels_rating_idx ON hotels (rating DESC);

CREATE TABLE amenities (
    id       bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name     text NOT NULL UNIQUE CHECK (length(btrim(name)) > 0),
    category text
);

CREATE TABLE hotel_amenities (
    hotel_id   bigint NOT NULL REFERENCES hotels (id) ON DELETE CASCADE,
    amenity_id bigint NOT NULL REFERENCES amenities (id) ON DELETE CASCADE,
    PRIMARY KEY (hotel_id, amenity_id)
);
CREATE INDEX hotel_amenities_amenity_idx ON hotel_amenities (amenity_id);

CREATE TABLE room_types (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    code        text NOT NULL UNIQUE CHECK (length(btrim(code)) > 0),
    name        text NOT NULL CHECK (length(btrim(name)) > 0),
    capacity    smallint NOT NULL CHECK (capacity BETWEEN 1 AND 12),
    beds        smallint NOT NULL CHECK (beds BETWEEN 1 AND 12),
    area_sqm    numeric(5, 2) CHECK (area_sqm > 0),
    description text
);

CREATE TABLE rooms (
    id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    hotel_id     bigint NOT NULL REFERENCES hotels (id) ON DELETE CASCADE,
    room_type_id bigint NOT NULL REFERENCES room_types (id) ON DELETE RESTRICT,
    number       text NOT NULL CHECK (length(btrim(number)) > 0),
    floor        smallint,
    is_active    boolean NOT NULL DEFAULT true,
    CONSTRAINT rooms_hotel_number_unique UNIQUE (hotel_id, number)
);
CREATE INDEX rooms_hotel_type_idx ON rooms (hotel_id, room_type_id) WHERE is_active;

-- Цена типа номера в конкретном отеле на конкретную дату.
-- По условию цена меняется не чаще одного раза в день.
CREATE TABLE room_rates (
    hotel_id     bigint NOT NULL REFERENCES hotels (id) ON DELETE CASCADE,
    room_type_id bigint NOT NULL REFERENCES room_types (id) ON DELETE CASCADE,
    rate_date    date NOT NULL,
    price        numeric(12, 2) NOT NULL CHECK (price >= 0),
    currency     text NOT NULL DEFAULT 'RUB' CHECK (currency ~ '^[A-Z]{3}$'),
    PRIMARY KEY (hotel_id, room_type_id, rate_date)
);
CREATE INDEX room_rates_date_idx ON room_rates (rate_date, price);

CREATE TABLE guests (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    email      text NOT NULL UNIQUE CHECK (position('@' IN email) > 1),
    first_name text NOT NULL CHECK (length(btrim(first_name)) > 0),
    last_name  text NOT NULL CHECK (length(btrim(last_name)) > 0),
    phone      text CHECK (phone ~ '^\+?[0-9 ()-]{7,20}$'),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE bookings (
    id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    guest_id     bigint NOT NULL REFERENCES guests (id) ON DELETE RESTRICT,
    hotel_id     bigint NOT NULL REFERENCES hotels (id) ON DELETE RESTRICT,
    check_in     date NOT NULL,
    check_out    date NOT NULL,
    status       text NOT NULL DEFAULT 'confirmed' CHECK (status IN ('confirmed', 'cancelled')),
    total_price  numeric(12, 2) NOT NULL DEFAULT 0 CHECK (total_price >= 0),
    currency     text NOT NULL DEFAULT 'RUB' CHECK (currency ~ '^[A-Z]{3}$'),
    created_at   timestamptz NOT NULL DEFAULT now(),
    cancelled_at timestamptz,
    CONSTRAINT bookings_dates_check CHECK (check_out > check_in),
    CONSTRAINT bookings_cancelled_at_check CHECK ((status = 'cancelled') = (cancelled_at IS NOT NULL))
);
CREATE INDEX bookings_guest_idx ON bookings (guest_id, created_at DESC);
CREATE INDEX bookings_hotel_dates_idx ON bookings (hotel_id, check_in, check_out);

-- Одна бронь может включать один и более номеров.
-- price - стоимость проживания в этом номере за весь период брони,
-- зафиксированная на момент создания брони.
CREATE TABLE booking_rooms (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    booking_id bigint NOT NULL REFERENCES bookings (id) ON DELETE CASCADE,
    room_id    bigint NOT NULL REFERENCES rooms (id) ON DELETE RESTRICT,
    price      numeric(12, 2) NOT NULL CHECK (price >= 0),
    CONSTRAINT booking_rooms_unique UNIQUE (booking_id, room_id)
);
CREATE INDEX booking_rooms_room_idx ON booking_rooms (room_id);

-- Календарь занятости: одна строка = один занятый номер на одну ночь.
-- Первичный ключ (room_id, stay_date) физически запрещает забронировать
-- один и тот же номер дважды на одну и ту же дату.
CREATE TABLE room_stays (
    room_id         bigint NOT NULL REFERENCES rooms (id) ON DELETE CASCADE,
    stay_date       date NOT NULL,
    booking_room_id bigint NOT NULL REFERENCES booking_rooms (id) ON DELETE CASCADE,
    PRIMARY KEY (room_id, stay_date)
);
CREATE INDEX room_stays_date_idx ON room_stays (stay_date);

CREATE TABLE hotel_reviews (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    hotel_id   bigint NOT NULL REFERENCES hotels (id) ON DELETE CASCADE,
    guest_id   bigint NOT NULL REFERENCES guests (id) ON DELETE CASCADE,
    booking_id bigint UNIQUE REFERENCES bookings (id) ON DELETE SET NULL,
    rating     smallint NOT NULL CHECK (rating BETWEEN 1 AND 5),
    comment    text,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX hotel_reviews_hotel_idx ON hotel_reviews (hotel_id, created_at DESC);

-- Триггер поддерживает денормализованные агрегаты отеля в актуальном
-- состоянии при любом изменении отзывов (в том числе через psql).
CREATE FUNCTION refresh_hotel_rating() RETURNS trigger
    LANGUAGE plpgsql
AS $$
DECLARE
    target_hotel   bigint;
    previous_hotel bigint;
BEGIN
    IF TG_OP = 'DELETE' THEN
        target_hotel := OLD.hotel_id;
    ELSE
        target_hotel := NEW.hotel_id;
    END IF;

    UPDATE hotels h
       SET rating = COALESCE((SELECT round(avg(r.rating)::numeric, 2)
                                FROM hotel_reviews r
                               WHERE r.hotel_id = h.id), 0),
           reviews_count = (SELECT count(*)
                              FROM hotel_reviews r
                             WHERE r.hotel_id = h.id)
     WHERE h.id = target_hotel;

    IF TG_OP = 'UPDATE' THEN
        previous_hotel := OLD.hotel_id;
        IF previous_hotel <> target_hotel THEN
            UPDATE hotels h
               SET rating = COALESCE((SELECT round(avg(r.rating)::numeric, 2)
                                        FROM hotel_reviews r
                                       WHERE r.hotel_id = h.id), 0),
                   reviews_count = (SELECT count(*)
                                      FROM hotel_reviews r
                                     WHERE r.hotel_id = h.id)
             WHERE h.id = previous_hotel;
        END IF;
    END IF;

    RETURN NULL;
END;
$$;

CREATE TRIGGER hotel_reviews_rating_trg
    AFTER INSERT OR UPDATE OR DELETE
    ON hotel_reviews
    FOR EACH ROW
EXECUTE FUNCTION refresh_hotel_rating();
