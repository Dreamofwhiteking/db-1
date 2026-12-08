package handlers

import "net/http"

// HotelAmenities - CRUD связи «отель - удобство» (таблица hotel_amenities).
type HotelAmenities struct {
	api *API
}

// NewHotelAmenities создаёт хендлеры связи отель-удобство.
func NewHotelAmenities(api *API) *HotelAmenities {
	return &HotelAmenities{api: api}
}

// List возвращает удобства отеля.
func (h *HotelAmenities) List(w http.ResponseWriter, req *http.Request) {
	hotelID, err := PathInt64(req, "hotel_id")
	if err != nil {
		WriteError(w, h.api.Logger(), err)
		return
	}

	items, err := h.api.Repo().ListHotelAmenities(req.Context(), hotelID)
	if err != nil {
		WriteError(w, h.api.Logger(), err)
		return
	}
	WriteJSON(w, http.StatusOK, items)
}

// Create привязывает удобство к отелю.
func (h *HotelAmenities) Create(w http.ResponseWriter, req *http.Request) {
	hotelID, err := PathInt64(req, "hotel_id")
	if err != nil {
		WriteError(w, h.api.Logger(), err)
		return
	}

	var body struct {
		AmenityID int64 `json:"amenity_id"`
	}
	if err := DecodeJSON(req, &body); err != nil {
		WriteError(w, h.api.Logger(), err)
		return
	}
	if body.AmenityID <= 0 {
		WriteError(w, h.api.Logger(), BadRequest("поле amenity_id обязательно и должно быть положительным"))
		return
	}

	if err := h.api.Repo().AddHotelAmenity(req.Context(), hotelID, body.AmenityID); err != nil {
		WriteError(w, h.api.Logger(), err)
		return
	}
	WriteJSON(w, http.StatusCreated, map[string]int64{
		"hotel_id":   hotelID,
		"amenity_id": body.AmenityID,
	})
}

// Delete отвязывает удобство от отеля.
func (h *HotelAmenities) Delete(w http.ResponseWriter, req *http.Request) {
	hotelID, err := PathInt64(req, "hotel_id")
	if err != nil {
		WriteError(w, h.api.Logger(), err)
		return
	}
	amenityID, err := PathInt64(req, "amenity_id")
	if err != nil {
		WriteError(w, h.api.Logger(), err)
		return
	}

	if err := h.api.Repo().RemoveHotelAmenity(req.Context(), hotelID, amenityID); err != nil {
		WriteError(w, h.api.Logger(), err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
