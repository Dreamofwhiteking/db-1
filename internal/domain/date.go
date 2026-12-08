package domain

import (
	"encoding/json"
	"fmt"
	"time"
)

// dateLayout - формат календарной даты в API.
const dateLayout = "2006-01-02"

// Date - календарная дата без времени (соответствует типу date в PostgreSQL).
// В JSON сериализуется строкой в формате YYYY-MM-DD.
type Date time.Time

// NewDate создаёт Date из time.Time, отбрасывая время.
func NewDate(t time.Time) Date {
	year, month, day := t.Date()
	return Date(time.Date(year, month, day, 0, 0, 0, 0, time.UTC))
}

// ParseDate разбирает дату в формате YYYY-MM-DD.
func ParseDate(s string) (Date, error) {
	t, err := time.Parse(dateLayout, s)
	if err != nil {
		return Date(time.Time{}), fmt.Errorf("некорректная дата %q, ожидается формат YYYY-MM-DD", s)
	}
	return Date(t), nil
}

// Time возвращает дату как time.Time (UTC, 00:00).
func (d Date) Time() time.Time { return time.Time(d) }

// String возвращает дату в формате YYYY-MM-DD.
func (d Date) String() string { return time.Time(d).Format(dateLayout) }

// IsZero сообщает, что дата не задана.
func (d Date) IsZero() bool { return time.Time(d).IsZero() }

// After сообщает, что d позже, чем other.
func (d Date) After(other Date) bool { return time.Time(d).After(time.Time(other)) }

// AddDays возвращает дату, сдвинутую на n дней.
func (d Date) AddDays(n int) Date { return Date(time.Time(d).AddDate(0, 0, n)) }

// Nights возвращает число ночей между d и other (то есть other - d).
func (d Date) Nights(other Date) int {
	return int(time.Time(other).Sub(time.Time(d)).Hours() / 24)
}

// MarshalJSON сериализует дату строкой YYYY-MM-DD.
func (d Date) MarshalJSON() ([]byte, error) {
	return json.Marshal(d.String())
}

// UnmarshalJSON разбирает дату из строки YYYY-MM-DD.
func (d *Date) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	parsed, err := ParseDate(s)
	if err != nil {
		return err
	}
	*d = parsed
	return nil
}
