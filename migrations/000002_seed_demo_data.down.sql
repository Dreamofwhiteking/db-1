TRUNCATE TABLE hotel_reviews, room_stays, booking_rooms, bookings, guests,
               room_rates, rooms, room_types, hotel_amenities, amenities,
               hotels, hotel_chains, cities, countries
    RESTART IDENTITY CASCADE;
