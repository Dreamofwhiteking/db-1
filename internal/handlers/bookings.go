package handlers

import (
	"net/http"

	"github.com/Dreamofwhiteking/db-1/internal/domain"
	"github.com/Dreamofwhiteking/db-1/internal/repository"
)

// Bookings - CRUD броней с транзакционной логикой занятия номеров.
type Bookings struct {
	api *API
}

// NewBookings создаёт хендлеры броней.
func NewBookings(api *API) *Bookings {
	return &Bookings{api: api}
}

// bookingCreateBody - тело запроса на создание брони.
type bookingCreateBody struct {
	GuestID  int64   `json:"guest_id"`
	HotelID  int64   `json:"hotel_id"`
	CheckIn  string  `json:"check_in"`
	CheckOut string  `json:"check_out"`
	RoomIDs  []int64 `json:"room_ids"`
}

// List возвращает список броней.
func (h *Bookings) List(w http.ResponseWriter, req *http.Request) {
	items, err := repository.Bookings.GetAll(req.Context(), h.api.DB())
	if err != nil {
		WriteError(w, h.api.Logger(), err)
		return
	}
	WriteJSON(w, http.StatusOK, items)
}

// Create создаёт бронь на один или несколько номеров.
func (h *Bookings) Create(w http.ResponseWriter, req *http.Request) {
	var body bookingCreateBody
	if err := DecodeJSON(req, &body); err != nil {
		WriteError(w, h.api.Logger(), err)
		return
	}

	if body.GuestID <= 0 || body.HotelID <= 0 {
		WriteError(w, h.api.Logger(), BadRequest("поля guest_id и hotel_id обязательны и должны быть положительными"))
		return
	}

	checkIn, err := domain.ParseDate(body.CheckIn)
	if err != nil {
		WriteError(w, h.api.Logger(), BadRequest("поле check_in: %v", err))
		return
	}
	checkOut, err := domain.ParseDate(body.CheckOut)
	if err != nil {
		WriteError(w, h.api.Logger(), BadRequest("поле check_out: %v", err))
		return
	}
	if !checkOut.After(checkIn) {
		WriteError(w, h.api.Logger(), BadRequest("дата выезда должна быть позже даты заезда"))
		return
	}

	roomIDs, err := uniqueRoomIDs(body.RoomIDs)
	if err != nil {
		WriteError(w, h.api.Logger(), err)
		return
	}

	details, err := h.api.Repo().CreateBooking(req.Context(), repository.CreateBookingInput{
		GuestID:  body.GuestID,
		HotelID:  body.HotelID,
		CheckIn:  checkIn,
		CheckOut: checkOut,
		RoomIDs:  roomIDs,
	})
	if err != nil {
		WriteError(w, h.api.Logger(), err)
		return
	}
	WriteJSON(w, http.StatusCreated, details)
}

// Read возвращает бронь вместе с номерами.
func (h *Bookings) Read(w http.ResponseWriter, req *http.Request) {
	id, err := PathInt64(req, "id")
	if err != nil {
		WriteError(w, h.api.Logger(), err)
		return
	}

	details, err := h.api.Repo().GetBookingDetails(req.Context(), id)
	if err != nil {
		WriteError(w, h.api.Logger(), err)
		return
	}
	WriteJSON(w, http.StatusOK, details)
}

// bookingPatchBody - тело запроса на частичное изменение брони.
type bookingPatchBody struct {
	GuestID *int64  `json:"guest_id"`
	Status  *string `json:"status"`
}

// Patch частично изменяет бронь: меняет гостя и/или отменяет её.
//
// Даты и состав номеров через PATCH не меняются - они связаны с календарём
// занятости; для других дат нужно отменить бронь и создать новую.
func (h *Bookings) Patch(w http.ResponseWriter, req *http.Request) {
	id, err := PathInt64(req, "id")
	if err != nil {
		WriteError(w, h.api.Logger(), err)
		return
	}

	var body bookingPatchBody
	if err := DecodeJSON(req, &body); err != nil {
		WriteError(w, h.api.Logger(), err)
		return
	}
	if body.GuestID == nil && body.Status == nil {
		WriteError(w, h.api.Logger(), errEmptyPatch())
		return
	}

	in := repository.UpdateBookingInput{GuestID: body.GuestID}
	if body.Status != nil {
		if *body.Status != domain.BookingStatusCancelled {
			WriteError(w, h.api.Logger(), BadRequest(
				"единственное допустимое изменение статуса - отмена: {\"status\": \"cancelled\"}"))
			return
		}
		in.Cancel = true
	}

	details, err := h.api.Repo().UpdateBooking(req.Context(), id, in)
	if err != nil {
		WriteError(w, h.api.Logger(), err)
		return
	}
	WriteJSON(w, http.StatusOK, details)
}

// Delete удаляет бронь (каскадно удаляются её номера и календарь занятости).
func (h *Bookings) Delete(w http.ResponseWriter, req *http.Request) {
	id, err := PathInt64(req, "id")
	if err != nil {
		WriteError(w, h.api.Logger(), err)
		return
	}

	if err := repository.Bookings.Delete(req.Context(), h.api.DB(), id); err != nil {
		WriteError(w, h.api.Logger(), err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// uniqueRoomIDs проверяет, что список номеров непустой и без повторов.
func uniqueRoomIDs(ids []int64) ([]int64, error) {
	if len(ids) == 0 {
		return nil, BadRequest("поле room_ids обязательно и должно содержать хотя бы один номер")
	}

	seen := make(map[int64]struct{}, len(ids))
	result := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id <= 0 {
			return nil, BadRequest("идентификаторы номеров должны быть положительными")
		}
		if _, ok := seen[id]; ok {
			return nil, BadRequest("номер %d указан в брони дважды", id)
		}
		seen[id] = struct{}{}
		result = append(result, id)
	}
	return result, nil
}
