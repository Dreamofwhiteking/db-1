package handlers

import (
	"github.com/Dreamofwhiteking/db-1/internal/domain"
	"github.com/Dreamofwhiteking/db-1/internal/repository"
)

// Конструкторы CRUD-ресурсов для простых сущностей системы.
// Декодеры тел запросов остаются приватными и подставляются здесь.

// NewHotelChainsResource - CRUD сетей отелей.
func NewHotelChainsResource(api *API) *Resource[domain.HotelChain] {
	return NewResource(api, repository.HotelChains, decodeHotelChainCreate, decodeHotelChainPatch)
}

// NewCountriesResource - CRUD стран.
func NewCountriesResource(api *API) *Resource[domain.Country] {
	return NewResource(api, repository.Countries, decodeCountryCreate, decodeCountryPatch)
}

// NewCitiesResource - CRUD городов.
func NewCitiesResource(api *API) *Resource[domain.City] {
	return NewResource(api, repository.Cities, decodeCityCreate, decodeCityPatch)
}

// NewHotelsResource - CRUD отелей.
func NewHotelsResource(api *API) *Resource[domain.Hotel] {
	return NewResource(api, repository.Hotels, decodeHotelCreate, decodeHotelPatch)
}

// NewAmenitiesResource - CRUD удобств.
func NewAmenitiesResource(api *API) *Resource[domain.Amenity] {
	return NewResource(api, repository.Amenities, decodeAmenityCreate, decodeAmenityPatch)
}

// NewRoomTypesResource - CRUD типов номеров.
func NewRoomTypesResource(api *API) *Resource[domain.RoomType] {
	return NewResource(api, repository.RoomTypes, decodeRoomTypeCreate, decodeRoomTypePatch)
}

// NewRoomsResource - CRUD номеров.
func NewRoomsResource(api *API) *Resource[domain.Room] {
	return NewResource(api, repository.Rooms, decodeRoomCreate, decodeRoomPatch)
}

// NewGuestsResource - CRUD гостей.
func NewGuestsResource(api *API) *Resource[domain.Guest] {
	return NewResource(api, repository.Guests, decodeGuestCreate, decodeGuestPatch)
}

// NewReviewsResource - CRUD отзывов.
func NewReviewsResource(api *API) *Resource[domain.HotelReview] {
	return NewResource(api, repository.HotelReviews, decodeReviewCreate, decodeReviewPatch)
}
