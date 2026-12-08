package repository

import (
	"context"
	"fmt"
	"math"

	"github.com/Dreamofwhiteking/db-1/internal/domain"
)

// CreateBookingInput - входные данные для создания брони.
type CreateBookingInput struct {
	GuestID  int64
	HotelID  int64
	CheckIn  domain.Date
	CheckOut domain.Date
	RoomIDs  []int64
}

// CreateBooking создаёт бронь, строки booking_rooms и календарь занятости
// room_stays в одной транзакции.
//
// Консистентность: первичный ключ room_stays (room_id, stay_date) не даёт
// забронировать один и тот же номер дважды на одну и ту же ночь. Если
// параллельная транзакция успела занять номер, вставка падает с 23505,
// транзакция откатывается, наружу уходит ErrDuplicate (http 409).
func (r *Repo) CreateBooking(ctx context.Context, in CreateBookingInput) (domain.BookingDetails, error) {
	if len(in.RoomIDs) == 0 {
		return domain.BookingDetails{}, fmt.Errorf("%w: не передан ни один номер", ErrInvalidValue)
	}
	if !in.CheckOut.After(in.CheckIn) {
		return domain.BookingDetails{}, fmt.Errorf("%w: дата выезда должна быть позже даты заезда", ErrInvalidValue)
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.BookingDetails{}, fmt.Errorf("начало транзакции: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// 1. Проверяем, что все номера принадлежат отелю, активны и существуют.
	roomTypes := make(map[int64]int64, len(in.RoomIDs))
	rows, err := tx.Query(ctx, `
		SELECT id, room_type_id
		  FROM rooms
		 WHERE hotel_id = $1
		   AND id = ANY($2::bigint[])
		   AND is_active`, in.HotelID, in.RoomIDs)
	if err != nil {
		return domain.BookingDetails{}, Classify(err)
	}
	for rows.Next() {
		var roomID, roomTypeID int64
		if err := rows.Scan(&roomID, &roomTypeID); err != nil {
			rows.Close()
			return domain.BookingDetails{}, Classify(err)
		}
		roomTypes[roomID] = roomTypeID
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return domain.BookingDetails{}, Classify(err)
	}
	rows.Close()

	if len(roomTypes) != len(in.RoomIDs) {
		return domain.BookingDetails{}, fmt.Errorf("%w: не все номера найдены в отеле %d",
			ErrInvalidValue, in.HotelID)
	}

	typeIDs := make([]int64, 0, len(roomTypes))
	seen := make(map[int64]struct{}, len(roomTypes))
	for _, typeID := range roomTypes {
		if _, ok := seen[typeID]; ok {
			continue
		}
		seen[typeID] = struct{}{}
		typeIDs = append(typeIDs, typeID)
	}

	// 2. Забираем тарифы на все ночи проживания.
	rates := make(map[int64]map[string]float64, len(typeIDs))
	currency := "RUB"
	rows, err = tx.Query(ctx, `
		SELECT room_type_id, to_char(rate_date, 'YYYY-MM-DD'), price::float8, currency
		  FROM room_rates
		 WHERE hotel_id = $1
		   AND room_type_id = ANY($2::bigint[])
		   AND rate_date >= $3::date
		   AND rate_date < $4::date`,
		in.HotelID, typeIDs, in.CheckIn.String(), in.CheckOut.String())
	if err != nil {
		return domain.BookingDetails{}, Classify(err)
	}
	for rows.Next() {
		var typeID int64
		var day, curr string
		var price float64
		if err := rows.Scan(&typeID, &day, &price, &curr); err != nil {
			rows.Close()
			return domain.BookingDetails{}, Classify(err)
		}
		if rates[typeID] == nil {
			rates[typeID] = make(map[string]float64)
		}
		rates[typeID][day] = price
		currency = curr
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return domain.BookingDetails{}, Classify(err)
	}
	rows.Close()

	// 3. Считаем стоимость каждого номера и брони целиком.
	nights := in.CheckIn.Nights(in.CheckOut)
	roomPrices := make(map[int64]float64, len(roomTypes))
	var total float64
	for roomID, typeID := range roomTypes {
		var sum float64
		day := in.CheckIn
		for i := 0; i < nights; i++ {
			price, ok := rates[typeID][day.String()]
			if !ok {
				return domain.BookingDetails{}, fmt.Errorf(
					"%w: нет тарифа на %s для типа номера %d", ErrInvalidValue, day, typeID)
			}
			sum += price
			day = day.AddDays(1)
		}
		roomPrices[roomID] = roundMoney(sum)
		total += sum
	}

	// 4. Создаём саму бронь.
	var bookingID int64
	err = tx.QueryRow(ctx, `
		INSERT INTO bookings (guest_id, hotel_id, check_in, check_out, status, total_price, currency)
		VALUES ($1, $2, $3::date, $4::date, 'confirmed', $5, $6)
		RETURNING id`,
		in.GuestID, in.HotelID, in.CheckIn.String(), in.CheckOut.String(),
		roundMoney(total), currency).Scan(&bookingID)
	if err != nil {
		return domain.BookingDetails{}, Classify(err)
	}

	// 5. Привязываем номера и занимаем каждую ночь в календаре.
	for roomID, price := range roomPrices {
		var bookingRoomID int64
		err = tx.QueryRow(ctx, `
			INSERT INTO booking_rooms (booking_id, room_id, price)
			VALUES ($1, $2, $3)
			RETURNING id`, bookingID, roomID, price).Scan(&bookingRoomID)
		if err != nil {
			return domain.BookingDetails{}, Classify(err)
		}

		day := in.CheckIn
		for i := 0; i < nights; i++ {
			if _, err := tx.Exec(ctx, `
				INSERT INTO room_stays (room_id, stay_date, booking_room_id)
				VALUES ($1, $2::date, $3)`, roomID, day.String(), bookingRoomID); err != nil {
				return domain.BookingDetails{}, Classify(err)
			}
			day = day.AddDays(1)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.BookingDetails{}, fmt.Errorf("коммит брони: %w", err)
	}
	return r.GetBookingDetails(ctx, bookingID)
}

// GetBookingDetails возвращает бронь вместе с входящими в неё номерами.
func (r *Repo) GetBookingDetails(ctx context.Context, id int64) (domain.BookingDetails, error) {
	booking, err := Bookings.GetByID(ctx, r.pool, id)
	if err != nil {
		return domain.BookingDetails{}, err
	}

	details := domain.BookingDetails{
		Booking: booking,
		Rooms:   make([]domain.BookingRoomView, 0, 4),
	}

	rows, err := r.pool.Query(ctx, `
		SELECT br.id, br.room_id, rm.number, rm.room_type_id, rt.name, br.price::float8
		  FROM booking_rooms br
		  JOIN rooms rm ON rm.id = br.room_id
		  JOIN room_types rt ON rt.id = rm.room_type_id
		 WHERE br.booking_id = $1
		 ORDER BY br.id`, id)
	if err != nil {
		return domain.BookingDetails{}, Classify(err)
	}
	defer rows.Close()

	for rows.Next() {
		var v domain.BookingRoomView
		if err := rows.Scan(&v.ID, &v.RoomID, &v.RoomNumber, &v.RoomTypeID, &v.RoomType, &v.Price); err != nil {
			return domain.BookingDetails{}, Classify(err)
		}
		details.Rooms = append(details.Rooms, v)
	}
	if err := rows.Err(); err != nil {
		return domain.BookingDetails{}, Classify(err)
	}
	return details, nil
}

// UpdateBookingInput - что можно частично изменить в брони.
type UpdateBookingInput struct {
	// GuestID - новый гость (nil - не менять).
	GuestID *int64
	// Cancel - отменить бронь.
	Cancel bool
}

// UpdateBooking частично обновляет бронь.
//
// Даты и состав номеров менять нельзя: они связаны с календарём занятости
// room_stays. Для других дат нужно отменить бронь и создать новую.
func (r *Repo) UpdateBooking(ctx context.Context, id int64, in UpdateBookingInput) (domain.BookingDetails, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.BookingDetails{}, fmt.Errorf("начало транзакции: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var status string
	if err := tx.QueryRow(ctx, `SELECT status FROM bookings WHERE id = $1 FOR UPDATE`, id).Scan(&status); err != nil {
		return domain.BookingDetails{}, Classify(err)
	}

	if in.Cancel && status != domain.BookingStatusCancelled {
		if _, err := tx.Exec(ctx, `
			DELETE FROM room_stays
			 WHERE booking_room_id IN (SELECT id FROM booking_rooms WHERE booking_id = $1)`, id); err != nil {
			return domain.BookingDetails{}, Classify(err)
		}
		if _, err := tx.Exec(ctx, `
			UPDATE bookings
			   SET status = 'cancelled', cancelled_at = now()
			 WHERE id = $1`, id); err != nil {
			return domain.BookingDetails{}, Classify(err)
		}
	}

	if in.GuestID != nil && !in.Cancel && status != domain.BookingStatusCancelled {
		if _, err := tx.Exec(ctx, `UPDATE bookings SET guest_id = $1 WHERE id = $2`, *in.GuestID, id); err != nil {
			return domain.BookingDetails{}, Classify(err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.BookingDetails{}, fmt.Errorf("коммит изменения брони: %w", err)
	}
	return r.GetBookingDetails(ctx, id)
}

// roundMoney округляет денежное значение до копеек.
func roundMoney(v float64) float64 {
	return math.Round(v*100) / 100
}
