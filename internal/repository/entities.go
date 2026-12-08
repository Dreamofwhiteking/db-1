package repository

import (
	"time"

	"github.com/Dreamofwhiteking/db-1/internal/domain"
)

// Описания таблиц для generic CRUD.
//
// SelectCols задан в том же порядке, в котором ScanRow разбирает строку.
// Денежные и дробные значения приводятся к float8 прямо в запросе,
// чтобы тип в Go и в PostgreSQL совпадали без промежуточных конвертаций.

// HotelChains - таблица hotel_chains.
var HotelChains = Entity[domain.HotelChain]{
	Table:      "hotel_chains",
	SelectCols: []string{"id", "name", "website"},
	InsertCols: []string{"name", "website"},
	UpdateCols: []string{"name", "website"},
	ScanRow: func(s Scanner) (domain.HotelChain, error) {
		var v domain.HotelChain
		err := s.Scan(&v.ID, &v.Name, &v.Website)
		return v, err
	},
}

// Countries - таблица countries.
var Countries = Entity[domain.Country]{
	Table:      "countries",
	SelectCols: []string{"id", "name", "iso_code"},
	InsertCols: []string{"name", "iso_code"},
	UpdateCols: []string{"name", "iso_code"},
	ScanRow: func(s Scanner) (domain.Country, error) {
		var v domain.Country
		err := s.Scan(&v.ID, &v.Name, &v.ISOCode)
		return v, err
	},
}

// Cities - таблица cities.
var Cities = Entity[domain.City]{
	Table:      "cities",
	SelectCols: []string{"id", "country_id", "name"},
	InsertCols: []string{"country_id", "name"},
	UpdateCols: []string{"country_id", "name"},
	ScanRow: func(s Scanner) (domain.City, error) {
		var v domain.City
		err := s.Scan(&v.ID, &v.CountryID, &v.Name)
		return v, err
	},
}

// Hotels - таблица hotels.
var Hotels = Entity[domain.Hotel]{
	Table: "hotels",
	SelectCols: []string{
		"id", "chain_id", "city_id", "name", "street_line", "postal_code",
		"stars", "description", "rating::float8", "reviews_count", "created_at",
	},
	InsertCols: []string{
		"chain_id", "city_id", "name", "street_line", "postal_code", "stars", "description",
	},
	UpdateCols: []string{
		"chain_id", "city_id", "name", "street_line", "postal_code", "stars", "description",
	},
	ScanRow: func(s Scanner) (domain.Hotel, error) {
		var v domain.Hotel
		err := s.Scan(
			&v.ID, &v.ChainID, &v.CityID, &v.Name, &v.StreetLine, &v.PostalCode,
			&v.Stars, &v.Description, &v.Rating, &v.ReviewsCount, &v.CreatedAt,
		)
		return v, err
	},
}

// Amenities - таблица amenities.
var Amenities = Entity[domain.Amenity]{
	Table:      "amenities",
	SelectCols: []string{"id", "name", "category"},
	InsertCols: []string{"name", "category"},
	UpdateCols: []string{"name", "category"},
	ScanRow: func(s Scanner) (domain.Amenity, error) {
		var v domain.Amenity
		err := s.Scan(&v.ID, &v.Name, &v.Category)
		return v, err
	},
}

// RoomTypes - таблица room_types.
var RoomTypes = Entity[domain.RoomType]{
	Table:      "room_types",
	SelectCols: []string{"id", "code", "name", "capacity", "beds", "area_sqm::float8", "description"},
	InsertCols: []string{"code", "name", "capacity", "beds", "area_sqm", "description"},
	UpdateCols: []string{"code", "name", "capacity", "beds", "area_sqm", "description"},
	ScanRow: func(s Scanner) (domain.RoomType, error) {
		var v domain.RoomType
		err := s.Scan(&v.ID, &v.Code, &v.Name, &v.Capacity, &v.Beds, &v.AreaSqm, &v.Description)
		return v, err
	},
}

// Rooms - таблица rooms.
var Rooms = Entity[domain.Room]{
	Table:      "rooms",
	SelectCols: []string{"id", "hotel_id", "room_type_id", "number", "floor", "is_active"},
	InsertCols: []string{"hotel_id", "room_type_id", "number", "floor", "is_active"},
	UpdateCols: []string{"hotel_id", "room_type_id", "number", "floor", "is_active"},
	ScanRow: func(s Scanner) (domain.Room, error) {
		var v domain.Room
		err := s.Scan(&v.ID, &v.HotelID, &v.RoomTypeID, &v.Number, &v.Floor, &v.IsActive)
		return v, err
	},
}

// RoomRates - таблица room_rates (составной первичный ключ).
var RoomRates = Entity[domain.RoomRate]{
	Table:      "room_rates",
	SelectCols: []string{"hotel_id", "room_type_id", "rate_date", "price::float8", "currency"},
	InsertCols: []string{"hotel_id", "room_type_id", "rate_date", "price", "currency"},
	UpdateCols: []string{"price", "currency"},
	ScanRow: func(s Scanner) (domain.RoomRate, error) {
		var v domain.RoomRate
		var rateDate time.Time
		err := s.Scan(&v.HotelID, &v.RoomTypeID, &rateDate, &v.Price, &v.Currency)
		if err != nil {
			return domain.RoomRate{}, err
		}
		v.RateDate = domain.NewDate(rateDate)
		return v, nil
	},
}

// Guests - таблица guests.
var Guests = Entity[domain.Guest]{
	Table:      "guests",
	SelectCols: []string{"id", "email", "first_name", "last_name", "phone", "created_at"},
	InsertCols: []string{"email", "first_name", "last_name", "phone"},
	UpdateCols: []string{"email", "first_name", "last_name", "phone"},
	ScanRow: func(s Scanner) (domain.Guest, error) {
		var v domain.Guest
		err := s.Scan(&v.ID, &v.Email, &v.FirstName, &v.LastName, &v.Phone, &v.CreatedAt)
		return v, err
	},
}

// Bookings - таблица bookings.
var Bookings = Entity[domain.Booking]{
	Table: "bookings",
	SelectCols: []string{
		"id", "guest_id", "hotel_id", "check_in", "check_out",
		"status", "total_price::float8", "currency", "created_at", "cancelled_at",
	},
	InsertCols: []string{"guest_id", "hotel_id", "check_in", "check_out", "status", "total_price", "currency"},
	UpdateCols: []string{"guest_id"},
	ScanRow: func(s Scanner) (domain.Booking, error) {
		var v domain.Booking
		var checkIn, checkOut time.Time
		err := s.Scan(
			&v.ID, &v.GuestID, &v.HotelID, &checkIn, &checkOut,
			&v.Status, &v.TotalPrice, &v.Currency, &v.CreatedAt, &v.CancelledAt,
		)
		if err != nil {
			return domain.Booking{}, err
		}
		v.CheckIn = domain.NewDate(checkIn)
		v.CheckOut = domain.NewDate(checkOut)
		return v, nil
	},
}

// HotelReviews - таблица hotel_reviews.
var HotelReviews = Entity[domain.HotelReview]{
	Table:      "hotel_reviews",
	SelectCols: []string{"id", "hotel_id", "guest_id", "booking_id", "rating", "comment", "created_at"},
	InsertCols: []string{"hotel_id", "guest_id", "booking_id", "rating", "comment"},
	UpdateCols: []string{"rating", "comment"},
	ScanRow: func(s Scanner) (domain.HotelReview, error) {
		var v domain.HotelReview
		err := s.Scan(&v.ID, &v.HotelID, &v.GuestID, &v.BookingID, &v.Rating, &v.Comment, &v.CreatedAt)
		return v, err
	},
}
