package repository

import (
	"context"

	"github.com/Dreamofwhiteking/db-1/internal/domain"
)

// CreateRoomRate вставляет тариф на дату.
//
// Дата передаётся строкой с явным приведением $3::date, чтобы результат
// не зависел от часового пояса сервера PostgreSQL.
func (r *Repo) CreateRoomRate(ctx context.Context, in domain.RoomRate) (domain.RoomRate, error) {
	currency := in.Currency
	if currency == "" {
		currency = "RUB"
	}
	return RoomRates.scanOne(r.pool.QueryRow(ctx, `
		INSERT INTO room_rates (hotel_id, room_type_id, rate_date, price, currency)
		VALUES ($1, $2, $3::date, $4, $5)
		RETURNING `+RoomRates.selectList(),
		in.HotelID, in.RoomTypeID, in.RateDate.String(), in.Price, currency))
}

// GetRoomRate возвращает тариф по составному ключу.
func (r *Repo) GetRoomRate(ctx context.Context, hotelID, roomTypeID int64, date domain.Date) (domain.RoomRate, error) {
	return RoomRates.GetWhere(ctx, r.pool,
		"hotel_id = $1 AND room_type_id = $2 AND rate_date = $3::date",
		hotelID, roomTypeID, date.String())
}

// UpdateRoomRate частично обновляет тариф (цену и/или валюту).
func (r *Repo) UpdateRoomRate(
	ctx context.Context,
	hotelID, roomTypeID int64,
	date domain.Date,
	price *float64,
	currency *string,
) (domain.RoomRate, error) {
	values := make(map[string]any, 2)
	if price != nil {
		values["price"] = *price
	}
	if currency != nil {
		values["currency"] = *currency
	}
	return RoomRates.UpdateWhere(ctx, r.pool,
		"hotel_id = $1 AND room_type_id = $2 AND rate_date = $3::date",
		[]any{hotelID, roomTypeID, date.String()}, values)
}

// DeleteRoomRate удаляет тариф по составному ключу.
func (r *Repo) DeleteRoomRate(ctx context.Context, hotelID, roomTypeID int64, date domain.Date) error {
	return RoomRates.DeleteWhere(ctx, r.pool,
		"hotel_id = $1 AND room_type_id = $2 AND rate_date = $3::date",
		hotelID, roomTypeID, date.String())
}
