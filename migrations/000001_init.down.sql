-- 000001_init.down.sql
-- Откат миграции 000001: удаляем всё в порядке, обратном созданию.

DROP TRIGGER IF EXISTS hotel_reviews_rating_trg ON hotel_reviews;
DROP FUNCTION IF EXISTS refresh_hotel_rating();

DROP TABLE IF EXISTS hotel_reviews;
DROP TABLE IF EXISTS room_stays;
DROP TABLE IF EXISTS booking_rooms;
DROP TABLE IF EXISTS bookings;
DROP TABLE IF EXISTS guests;
DROP TABLE IF EXISTS room_rates;
DROP TABLE IF EXISTS rooms;
DROP TABLE IF EXISTS room_types;
DROP TABLE IF EXISTS hotel_amenities;
DROP TABLE IF EXISTS amenities;
DROP TABLE IF EXISTS hotels;
DROP TABLE IF EXISTS hotel_chains;
DROP TABLE IF EXISTS cities;
DROP TABLE IF EXISTS countries;
