package repository

import (
	"context"

	"github.com/Dreamofwhiteking/db-1/internal/domain"
)

// AddHotelAmenity привязывает удобство к отелю.
func (r *Repo) AddHotelAmenity(ctx context.Context, hotelID, amenityID int64) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO hotel_amenities (hotel_id, amenity_id) VALUES ($1, $2)`,
		hotelID, amenityID)
	return Classify(err)
}

// RemoveHotelAmenity отвязывает удобство от отеля.
func (r *Repo) RemoveHotelAmenity(ctx context.Context, hotelID, amenityID int64) error {
	tag, err := r.pool.Exec(ctx,
		`DELETE FROM hotel_amenities WHERE hotel_id = $1 AND amenity_id = $2`,
		hotelID, amenityID)
	if err != nil {
		return Classify(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// ListHotelAmenities возвращает удобства отеля.
func (r *Repo) ListHotelAmenities(ctx context.Context, hotelID int64) ([]domain.Amenity, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT a.id, a.name, a.category
		  FROM amenities a
		  JOIN hotel_amenities ha ON ha.amenity_id = a.id
		 WHERE ha.hotel_id = $1
		 ORDER BY a.name`, hotelID)
	if err != nil {
		return nil, Classify(err)
	}
	defer rows.Close()

	items := make([]domain.Amenity, 0, 8)
	for rows.Next() {
		var v domain.Amenity
		if err := rows.Scan(&v.ID, &v.Name, &v.Category); err != nil {
			return nil, Classify(err)
		}
		items = append(items, v)
	}
	if err := rows.Err(); err != nil {
		return nil, Classify(err)
	}
	return items, nil
}
