package handlers

import (
	"net/http"

	"github.com/Dreamofwhiteking/db-1/internal/domain"
)

// RoomRates - CRUD тарифов (цена типа номера в отеле на дату).
//
// У таблицы составной первичный ключ, поэтому адрес строки содержит
// три параметра: /room-rates/{hotel_id}/{room_type_id}/{date}.
type RoomRates struct {
	api *API
}

// NewRoomRates создаёт хендлеры тарифов.
func NewRoomRates(api *API) *RoomRates {
	return &RoomRates{api: api}
}

// roomRateKey разбирает составной ключ из пути запроса.
func roomRateKey(req *http.Request) (int64, int64, domain.Date, error) {
	var date domain.Date

	hotelID, err := PathInt64(req, "hotel_id")
	if err != nil {
		return 0, 0, date, err
	}
	roomTypeID, err := PathInt64(req, "room_type_id")
	if err != nil {
		return 0, 0, date, err
	}
	date, err = PathDate(req, "date")
	if err != nil {
		return 0, 0, date, err
	}
	return hotelID, roomTypeID, date, nil
}

// Create добавляет тариф на дату.
func (h *RoomRates) Create(w http.ResponseWriter, req *http.Request) {
	var body struct {
		HotelID    int64   `json:"hotel_id"`
		RoomTypeID int64   `json:"room_type_id"`
		RateDate   string  `json:"rate_date"`
		Price      float64 `json:"price"`
		Currency   string  `json:"currency"`
	}
	if err := DecodeJSON(req, &body); err != nil {
		WriteError(w, h.api.Logger(), err)
		return
	}
	if body.HotelID <= 0 || body.RoomTypeID <= 0 {
		WriteError(w, h.api.Logger(), BadRequest("поля hotel_id и room_type_id обязательны"))
		return
	}
	date, err := domain.ParseDate(body.RateDate)
	if err != nil {
		WriteError(w, h.api.Logger(), BadRequest("поле rate_date: %v", err))
		return
	}
	if body.Price < 0 {
		WriteError(w, h.api.Logger(), BadRequest("поле price не может быть отрицательным"))
		return
	}

	rate, err := h.api.Repo().CreateRoomRate(req.Context(), domain.RoomRate{
		HotelID:    body.HotelID,
		RoomTypeID: body.RoomTypeID,
		RateDate:   date,
		Price:      body.Price,
		Currency:   body.Currency,
	})
	if err != nil {
		WriteError(w, h.api.Logger(), err)
		return
	}
	WriteJSON(w, http.StatusCreated, rate)
}

// Read возвращает тариф по составному ключу.
func (h *RoomRates) Read(w http.ResponseWriter, req *http.Request) {
	hotelID, roomTypeID, date, err := roomRateKey(req)
	if err != nil {
		WriteError(w, h.api.Logger(), err)
		return
	}

	rate, err := h.api.Repo().GetRoomRate(req.Context(), hotelID, roomTypeID, date)
	if err != nil {
		WriteError(w, h.api.Logger(), err)
		return
	}
	WriteJSON(w, http.StatusOK, rate)
}

// Patch частично обновляет тариф (цену и/или валюту).
func (h *RoomRates) Patch(w http.ResponseWriter, req *http.Request) {
	hotelID, roomTypeID, date, err := roomRateKey(req)
	if err != nil {
		WriteError(w, h.api.Logger(), err)
		return
	}

	var body struct {
		Price    *float64 `json:"price"`
		Currency *string  `json:"currency"`
	}
	if err := DecodeJSON(req, &body); err != nil {
		WriteError(w, h.api.Logger(), err)
		return
	}
	if body.Price == nil && body.Currency == nil {
		WriteError(w, h.api.Logger(), errEmptyPatch())
		return
	}

	rate, err := h.api.Repo().UpdateRoomRate(req.Context(), hotelID, roomTypeID, date, body.Price, body.Currency)
	if err != nil {
		WriteError(w, h.api.Logger(), err)
		return
	}
	WriteJSON(w, http.StatusOK, rate)
}

// Delete удаляет тариф по составному ключу.
func (h *RoomRates) Delete(w http.ResponseWriter, req *http.Request) {
	hotelID, roomTypeID, date, err := roomRateKey(req)
	if err != nil {
		WriteError(w, h.api.Logger(), err)
		return
	}

	if err := h.api.Repo().DeleteRoomRate(req.Context(), hotelID, roomTypeID, date); err != nil {
		WriteError(w, h.api.Logger(), err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
