package handlers

import (
	"github.com/Dreamofwhiteking/db-1/internal/domain"
	"github.com/Dreamofwhiteking/db-1/internal/repository"
)

func NewHotelChainsResource(api *API) *Resource[domain.HotelChain] {
	return NewResource(api, repository.HotelChains, decodeHotelChainCreate, decodeHotelChainPatch)
}

func NewCountriesResource(api *API) *Resource[domain.Country] {
	return NewResource(api, repository.Countries, decodeCountryCreate, decodeCountryPatch)
}

func NewCitiesResource(api *API) *Resource[domain.City] {
	return NewResource(api, repository.Cities, decodeCityCreate, decodeCityPatch)
}

func NewHotelsResource(api *API) *Resource[domain.Hotel] {
	return NewResource(api, repository.Hotels, decodeHotelCreate, decodeHotelPatch)
}

func NewAmenitiesResource(api *API) *Resource[domain.Amenity] {
	return NewResource(api, repository.Amenities, decodeAmenityCreate, decodeAmenityPatch)
}

func NewRoomTypesResource(api *API) *Resource[domain.RoomType] {
	return NewResource(api, repository.RoomTypes, decodeRoomTypeCreate, decodeRoomTypePatch)
}

func NewRoomsResource(api *API) *Resource[domain.Room] {
	return NewResource(api, repository.Rooms, decodeRoomCreate, decodeRoomPatch)
}

func NewGuestsResource(api *API) *Resource[domain.Guest] {
	return NewResource(api, repository.Guests, decodeGuestCreate, decodeGuestPatch)
}

func NewReviewsResource(api *API) *Resource[domain.HotelReview] {
	return NewResource(api, repository.HotelReviews, decodeReviewCreate, decodeReviewPatch)
}
