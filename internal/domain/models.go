package domain

import "time"

// HotelChain - сеть отелей.
type HotelChain struct {
	ID      int64   `json:"id"`
	Name    string  `json:"name"`
	Website *string `json:"website"`
}

// Country - страна.
type Country struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	ISOCode string `json:"iso_code"`
}

// City - город.
type City struct {
	ID        int64  `json:"id"`
	CountryID int64  `json:"country_id"`
	Name      string `json:"name"`
}

// Hotel - отель сети.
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

// Amenity - удобство отеля (Wi-Fi, бассейн и т.п.).
type Amenity struct {
	ID       int64   `json:"id"`
	Name     string  `json:"name"`
	Category *string `json:"category"`
}

// HotelAmenity - связь отеля и удобства.
type HotelAmenity struct {
	HotelID   int64 `json:"hotel_id"`
	AmenityID int64 `json:"amenity_id"`
}

// RoomType - тип (категория) номера.
type RoomType struct {
	ID          int64    `json:"id"`
	Code        string   `json:"code"`
	Name        string   `json:"name"`
	Capacity    int16    `json:"capacity"`
	Beds        int16    `json:"beds"`
	AreaSqm     *float64 `json:"area_sqm"`
	Description *string  `json:"description"`
}

// Room - конкретный физический номер в отеле.
type Room struct {
	ID         int64  `json:"id"`
	HotelID    int64  `json:"hotel_id"`
	RoomTypeID int64  `json:"room_type_id"`
	Number     string `json:"number"`
	Floor      *int16 `json:"floor"`
	IsActive   bool   `json:"is_active"`
}

// RoomRate - цена типа номера в отеле на конкретную дату.
type RoomRate struct {
	HotelID    int64   `json:"hotel_id"`
	RoomTypeID int64   `json:"room_type_id"`
	RateDate   Date    `json:"rate_date"`
	Price      float64 `json:"price"`
	Currency   string  `json:"currency"`
}

// Guest - гость (пользователь) сервиса.
type Guest struct {
	ID        int64     `json:"id"`
	Email     string    `json:"email"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Phone     *string   `json:"phone"`
	CreatedAt time.Time `json:"created_at"`
}

// BookingStatus - статус брони.
const (
	BookingStatusConfirmed = "confirmed"
	BookingStatusCancelled = "cancelled"
)

// Booking - бронь. Одна бронь может содержать один и более номеров.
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

// BookingRoomView - номер в составе брони.
type BookingRoomView struct {
	ID         int64   `json:"id"`
	RoomID     int64   `json:"room_id"`
	RoomNumber string  `json:"room_number"`
	RoomTypeID int64   `json:"room_type_id"`
	RoomType   string  `json:"room_type"`
	Price      float64 `json:"price"`
}

// BookingDetails - бронь вместе с входящими в неё номерами.
type BookingDetails struct {
	Booking
	Rooms []BookingRoomView `json:"rooms"`
}

// HotelReview - отзыв гостя об отеле.
type HotelReview struct {
	ID        int64     `json:"id"`
	HotelID   int64     `json:"hotel_id"`
	GuestID   int64     `json:"guest_id"`
	BookingID *int64    `json:"booking_id"`
	Rating    int16     `json:"rating"`
	Comment   *string   `json:"comment"`
	CreatedAt time.Time `json:"created_at"`
}
