package domain

import "time"

type HotelChain struct {
	ID      int64   `json:"id"`
	Name    string  `json:"name"`
	Website *string `json:"website"`
}

type Country struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	ISOCode string `json:"iso_code"`
}

type City struct {
	ID        int64  `json:"id"`
	CountryID int64  `json:"country_id"`
	Name      string `json:"name"`
}

type Hotel struct {
	ID           int64     `json:"id"`
	ChainID      int64     `json:"chain_id"`
	CityID       int64     `json:"city_id"`
	Name         string    `json:"name"`
	StreetLine   string    `json:"street_line"`
	PostalCode   *string   `json:"postal_code"`
	Stars        int16     `json:"stars"`
	Description  *string   `json:"description"`
	Rating       float64   `json:"rating"`
	ReviewsCount int32     `json:"reviews_count"`
	CreatedAt    time.Time `json:"created_at"`
}

type Amenity struct {
	ID       int64   `json:"id"`
	Name     string  `json:"name"`
	Category *string `json:"category"`
}

type HotelAmenity struct {
	HotelID   int64 `json:"hotel_id"`
	AmenityID int64 `json:"amenity_id"`
}

type RoomType struct {
	ID          int64    `json:"id"`
	Code        string   `json:"code"`
	Name        string   `json:"name"`
	Capacity    int16    `json:"capacity"`
	Beds        int16    `json:"beds"`
	AreaSqm     *float64 `json:"area_sqm"`
	Description *string  `json:"description"`
}

type Room struct {
	ID         int64  `json:"id"`
	HotelID    int64  `json:"hotel_id"`
	RoomTypeID int64  `json:"room_type_id"`
	Number     string `json:"number"`
	Floor      *int16 `json:"floor"`
	IsActive   bool   `json:"is_active"`
}

type RoomRate struct {
	HotelID    int64   `json:"hotel_id"`
	RoomTypeID int64   `json:"room_type_id"`
	RateDate   Date    `json:"rate_date"`
	Price      float64 `json:"price"`
	Currency   string  `json:"currency"`
}

type Guest struct {
	ID        int64     `json:"id"`
	Email     string    `json:"email"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Phone     *string   `json:"phone"`
	CreatedAt time.Time `json:"created_at"`
}

const (
	BookingStatusConfirmed = "confirmed"
	BookingStatusCancelled = "cancelled"
)

type Booking struct {
	ID          int64      `json:"id"`
	GuestID     int64      `json:"guest_id"`
	HotelID     int64      `json:"hotel_id"`
	CheckIn     Date       `json:"check_in"`
	CheckOut    Date       `json:"check_out"`
	Status      string     `json:"status"`
	TotalPrice  float64    `json:"total_price"`
	Currency    string     `json:"currency"`
	CreatedAt   time.Time  `json:"created_at"`
	CancelledAt *time.Time `json:"cancelled_at"`
}

type BookingRoomView struct {
	ID         int64   `json:"id"`
	RoomID     int64   `json:"room_id"`
	RoomNumber string  `json:"room_number"`
	RoomTypeID int64   `json:"room_type_id"`
	RoomType   string  `json:"room_type"`
	Price      float64 `json:"price"`
}

type BookingDetails struct {
	Booking
	Rooms []BookingRoomView `json:"rooms"`
}

type HotelReview struct {
	ID        int64     `json:"id"`
	HotelID   int64     `json:"hotel_id"`
	GuestID   int64     `json:"guest_id"`
	BookingID *int64    `json:"booking_id"`
	Rating    int16     `json:"rating"`
	Comment   *string   `json:"comment"`
	CreatedAt time.Time `json:"created_at"`
}
