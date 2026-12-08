package handlers

import (
	"net/http"
	"strings"
)

// Patch - набор колонок для частичного обновления строки (PATCH).
type Patch map[string]any

// SetString кладёт строковое поле, если оно передано в запросе.
func (p Patch) SetString(column string, value *string) {
	if value != nil {
		p[column] = *value
	}
}

// SetInt64 кладёт целочисленное поле, если оно передано в запросе.
func (p Patch) SetInt64(column string, value *int64) {
	if value != nil {
		p[column] = *value
	}
}

// SetInt32 кладёт целочисленное поле (integer в БД).
func (p Patch) SetInt32(column string, value *int32) {
	if value != nil {
		p[column] = *value
	}
}

// SetInt16 кладёт целочисленное поле (smallint в БД).
func (p Patch) SetInt16(column string, value *int16) {
	if value != nil {
		p[column] = *value
	}
}

// SetFloat64 кладёт дробное поле.
func (p Patch) SetFloat64(column string, value *float64) {
	if value != nil {
		p[column] = *value
	}
}

// SetBool кладёт логическое поле.
func (p Patch) SetBool(column string, value *bool) {
	if value != nil {
		p[column] = *value
	}
}

// Empty сообщает, что в запросе не было ни одного поля.
func (p Patch) Empty() bool { return len(p) == 0 }

// nullString превращает необязательную строку в NULL для БД.
func nullString(value *string) any {
	if value == nil {
		return nil
	}
	return *value
}

// nullInt64 превращает необязательное число в NULL для БД.
func nullInt64(value *int64) any {
	if value == nil {
		return nil
	}
	return *value
}

// nullInt16 превращает необязательное число в NULL для БД.
func nullInt16(value *int16) any {
	if value == nil {
		return nil
	}
	return *value
}

// nullFloat64 превращает необязательное число в NULL для БД.
func nullFloat64(value *float64) any {
	if value == nil {
		return nil
	}
	return *value
}

// errEmptyPatch - общая ошибка для пустого PATCH-тела.
func errEmptyPatch() error {
	return BadRequest("не передано ни одного поля для изменения")
}

// --- Сети отелей ---------------------------------------------------------

func decodeHotelChainCreate(req *http.Request) (map[string]any, error) {
	var body struct {
		Name    string  `json:"name"`
		Website *string `json:"website"`
	}
	if err := DecodeJSON(req, &body); err != nil {
		return nil, err
	}
	if strings.TrimSpace(body.Name) == "" {
		return nil, BadRequest("поле name обязательно")
	}
	return map[string]any{
		"name":    strings.TrimSpace(body.Name),
		"website": nullString(body.Website),
	}, nil
}

func decodeHotelChainPatch(req *http.Request) (map[string]any, error) {
	var body struct {
		Name    *string `json:"name"`
		Website *string `json:"website"`
	}
	if err := DecodeJSON(req, &body); err != nil {
		return nil, err
	}
	patch := Patch{}
	patch.SetString("name", body.Name)
	patch.SetString("website", body.Website)
	if patch.Empty() {
		return nil, errEmptyPatch()
	}
	return patch, nil
}

// --- Страны и города -----------------------------------------------------

func decodeCountryCreate(req *http.Request) (map[string]any, error) {
	var body struct {
		Name    string `json:"name"`
		ISOCode string `json:"iso_code"`
	}
	if err := DecodeJSON(req, &body); err != nil {
		return nil, err
	}
	if strings.TrimSpace(body.Name) == "" {
		return nil, BadRequest("поле name обязательно")
	}
	if len(body.ISOCode) != 2 {
		return nil, BadRequest("поле iso_code должно состоять из двух латинских букв")
	}
	return map[string]any{
		"name":     strings.TrimSpace(body.Name),
		"iso_code": strings.ToUpper(strings.TrimSpace(body.ISOCode)),
	}, nil
}

func decodeCountryPatch(req *http.Request) (map[string]any, error) {
	var body struct {
		Name    *string `json:"name"`
		ISOCode *string `json:"iso_code"`
	}
	if err := DecodeJSON(req, &body); err != nil {
		return nil, err
	}
	patch := Patch{}
	patch.SetString("name", body.Name)
	patch.SetString("iso_code", body.ISOCode)
	if patch.Empty() {
		return nil, errEmptyPatch()
	}
	return patch, nil
}

func decodeCityCreate(req *http.Request) (map[string]any, error) {
	var body struct {
		CountryID int64  `json:"country_id"`
		Name      string `json:"name"`
	}
	if err := DecodeJSON(req, &body); err != nil {
		return nil, err
	}
	if body.CountryID <= 0 {
		return nil, BadRequest("поле country_id обязательно и должно быть положительным")
	}
	if strings.TrimSpace(body.Name) == "" {
		return nil, BadRequest("поле name обязательно")
	}
	return map[string]any{
		"country_id": body.CountryID,
		"name":       strings.TrimSpace(body.Name),
	}, nil
}

func decodeCityPatch(req *http.Request) (map[string]any, error) {
	var body struct {
		CountryID *int64  `json:"country_id"`
		Name      *string `json:"name"`
	}
	if err := DecodeJSON(req, &body); err != nil {
		return nil, err
	}
	patch := Patch{}
	patch.SetInt64("country_id", body.CountryID)
	patch.SetString("name", body.Name)
	if patch.Empty() {
		return nil, errEmptyPatch()
	}
	return patch, nil
}

// --- Отели ---------------------------------------------------------------

func decodeHotelCreate(req *http.Request) (map[string]any, error) {
	var body struct {
		ChainID     int64   `json:"chain_id"`
		CityID      int64   `json:"city_id"`
		Name        string  `json:"name"`
		StreetLine  string  `json:"street_line"`
		PostalCode  *string `json:"postal_code"`
		Stars       int16   `json:"stars"`
		Description *string `json:"description"`
	}
	if err := DecodeJSON(req, &body); err != nil {
		return nil, err
	}
	if body.ChainID <= 0 || body.CityID <= 0 {
		return nil, BadRequest("поля chain_id и city_id обязательны и должны быть положительными")
	}
	if strings.TrimSpace(body.Name) == "" {
		return nil, BadRequest("поле name обязательно")
	}
	if strings.TrimSpace(body.StreetLine) == "" {
		return nil, BadRequest("поле street_line обязательно")
	}
	if body.Stars < 1 || body.Stars > 5 {
		return nil, BadRequest("поле stars должно быть в диапазоне 1..5")
	}
	return map[string]any{
		"chain_id":    body.ChainID,
		"city_id":     body.CityID,
		"name":        strings.TrimSpace(body.Name),
		"street_line": strings.TrimSpace(body.StreetLine),
		"postal_code": nullString(body.PostalCode),
		"stars":       body.Stars,
		"description": nullString(body.Description),
	}, nil
}

func decodeHotelPatch(req *http.Request) (map[string]any, error) {
	var body struct {
		ChainID     *int64  `json:"chain_id"`
		CityID      *int64  `json:"city_id"`
		Name        *string `json:"name"`
		StreetLine  *string `json:"street_line"`
		PostalCode  *string `json:"postal_code"`
		Stars       *int16  `json:"stars"`
		Description *string `json:"description"`
	}
	if err := DecodeJSON(req, &body); err != nil {
		return nil, err
	}
	patch := Patch{}
	patch.SetInt64("chain_id", body.ChainID)
	patch.SetInt64("city_id", body.CityID)
	patch.SetString("name", body.Name)
	patch.SetString("street_line", body.StreetLine)
	patch.SetString("postal_code", body.PostalCode)
	patch.SetInt16("stars", body.Stars)
	patch.SetString("description", body.Description)
	if patch.Empty() {
		return nil, errEmptyPatch()
	}
	return patch, nil
}

// --- Удобства ------------------------------------------------------------

func decodeAmenityCreate(req *http.Request) (map[string]any, error) {
	var body struct {
		Name     string  `json:"name"`
		Category *string `json:"category"`
	}
	if err := DecodeJSON(req, &body); err != nil {
		return nil, err
	}
	if strings.TrimSpace(body.Name) == "" {
		return nil, BadRequest("поле name обязательно")
	}
	return map[string]any{
		"name":     strings.TrimSpace(body.Name),
		"category": nullString(body.Category),
	}, nil
}

func decodeAmenityPatch(req *http.Request) (map[string]any, error) {
	var body struct {
		Name     *string `json:"name"`
		Category *string `json:"category"`
	}
	if err := DecodeJSON(req, &body); err != nil {
		return nil, err
	}
	patch := Patch{}
	patch.SetString("name", body.Name)
	patch.SetString("category", body.Category)
	if patch.Empty() {
		return nil, errEmptyPatch()
	}
	return patch, nil
}

// --- Типы номеров --------------------------------------------------------

func decodeRoomTypeCreate(req *http.Request) (map[string]any, error) {
	var body struct {
		Code        string   `json:"code"`
		Name        string   `json:"name"`
		Capacity    int16    `json:"capacity"`
		Beds        int16    `json:"beds"`
		AreaSqm     *float64 `json:"area_sqm"`
		Description *string  `json:"description"`
	}
	if err := DecodeJSON(req, &body); err != nil {
		return nil, err
	}
	if strings.TrimSpace(body.Code) == "" || strings.TrimSpace(body.Name) == "" {
		return nil, BadRequest("поля code и name обязательны")
	}
	if body.Capacity < 1 || body.Capacity > 12 {
		return nil, BadRequest("поле capacity должно быть в диапазоне 1..12")
	}
	if body.Beds < 1 || body.Beds > 12 {
		return nil, BadRequest("поле beds должно быть в диапазоне 1..12")
	}
	return map[string]any{
		"code":        strings.TrimSpace(body.Code),
		"name":        strings.TrimSpace(body.Name),
		"capacity":    body.Capacity,
		"beds":        body.Beds,
		"area_sqm":    nullFloat64(body.AreaSqm),
		"description": nullString(body.Description),
	}, nil
}

func decodeRoomTypePatch(req *http.Request) (map[string]any, error) {
	var body struct {
		Code        *string  `json:"code"`
		Name        *string  `json:"name"`
		Capacity    *int16   `json:"capacity"`
		Beds        *int16   `json:"beds"`
		AreaSqm     *float64 `json:"area_sqm"`
		Description *string  `json:"description"`
	}
	if err := DecodeJSON(req, &body); err != nil {
		return nil, err
	}
	patch := Patch{}
	patch.SetString("code", body.Code)
	patch.SetString("name", body.Name)
	patch.SetInt16("capacity", body.Capacity)
	patch.SetInt16("beds", body.Beds)
	patch.SetFloat64("area_sqm", body.AreaSqm)
	patch.SetString("description", body.Description)
	if patch.Empty() {
		return nil, errEmptyPatch()
	}
	return patch, nil
}

// --- Номера --------------------------------------------------------------

func decodeRoomCreate(req *http.Request) (map[string]any, error) {
	var body struct {
		HotelID    int64  `json:"hotel_id"`
		RoomTypeID int64  `json:"room_type_id"`
		Number     string `json:"number"`
		Floor      *int16 `json:"floor"`
		IsActive   *bool  `json:"is_active"`
	}
	if err := DecodeJSON(req, &body); err != nil {
		return nil, err
	}
	if body.HotelID <= 0 || body.RoomTypeID <= 0 {
		return nil, BadRequest("поля hotel_id и room_type_id обязательны и должны быть положительными")
	}
	if strings.TrimSpace(body.Number) == "" {
		return nil, BadRequest("поле number обязательно")
	}

	isActive := true
	if body.IsActive != nil {
		isActive = *body.IsActive
	}
	return map[string]any{
		"hotel_id":     body.HotelID,
		"room_type_id": body.RoomTypeID,
		"number":       strings.TrimSpace(body.Number),
		"floor":        nullInt16(body.Floor),
		"is_active":    isActive,
	}, nil
}

func decodeRoomPatch(req *http.Request) (map[string]any, error) {
	var body struct {
		HotelID    *int64  `json:"hotel_id"`
		RoomTypeID *int64  `json:"room_type_id"`
		Number     *string `json:"number"`
		Floor      *int16  `json:"floor"`
		IsActive   *bool   `json:"is_active"`
	}
	if err := DecodeJSON(req, &body); err != nil {
		return nil, err
	}
	patch := Patch{}
	patch.SetInt64("hotel_id", body.HotelID)
	patch.SetInt64("room_type_id", body.RoomTypeID)
	patch.SetString("number", body.Number)
	patch.SetInt16("floor", body.Floor)
	patch.SetBool("is_active", body.IsActive)
	if patch.Empty() {
		return nil, errEmptyPatch()
	}
	return patch, nil
}

// --- Гости ---------------------------------------------------------------

func decodeGuestCreate(req *http.Request) (map[string]any, error) {
	var body struct {
		Email     string  `json:"email"`
		FirstName string  `json:"first_name"`
		LastName  string  `json:"last_name"`
		Phone     *string `json:"phone"`
	}
	if err := DecodeJSON(req, &body); err != nil {
		return nil, err
	}
	if !strings.Contains(body.Email, "@") {
		return nil, BadRequest("поле email обязательно и должно содержать символ @")
	}
	if strings.TrimSpace(body.FirstName) == "" || strings.TrimSpace(body.LastName) == "" {
		return nil, BadRequest("поля first_name и last_name обязательны")
	}
	return map[string]any{
		"email":      strings.TrimSpace(body.Email),
		"first_name": strings.TrimSpace(body.FirstName),
		"last_name":  strings.TrimSpace(body.LastName),
		"phone":      nullString(body.Phone),
	}, nil
}

func decodeGuestPatch(req *http.Request) (map[string]any, error) {
	var body struct {
		Email     *string `json:"email"`
		FirstName *string `json:"first_name"`
		LastName  *string `json:"last_name"`
		Phone     *string `json:"phone"`
	}
	if err := DecodeJSON(req, &body); err != nil {
		return nil, err
	}
	patch := Patch{}
	patch.SetString("email", body.Email)
	patch.SetString("first_name", body.FirstName)
	patch.SetString("last_name", body.LastName)
	patch.SetString("phone", body.Phone)
	if patch.Empty() {
		return nil, errEmptyPatch()
	}
	return patch, nil
}

// --- Отзывы --------------------------------------------------------------

func decodeReviewCreate(req *http.Request) (map[string]any, error) {
	var body struct {
		HotelID   int64   `json:"hotel_id"`
		GuestID   int64   `json:"guest_id"`
		BookingID *int64  `json:"booking_id"`
		Rating    int16   `json:"rating"`
		Comment   *string `json:"comment"`
	}
	if err := DecodeJSON(req, &body); err != nil {
		return nil, err
	}
	if body.HotelID <= 0 || body.GuestID <= 0 {
		return nil, BadRequest("поля hotel_id и guest_id обязательны и должны быть положительными")
	}
	if body.Rating < 1 || body.Rating > 5 {
		return nil, BadRequest("поле rating должно быть в диапазоне 1..5")
	}
	return map[string]any{
		"hotel_id":   body.HotelID,
		"guest_id":   body.GuestID,
		"booking_id": nullInt64(body.BookingID),
		"rating":     body.Rating,
		"comment":    nullString(body.Comment),
	}, nil
}

func decodeReviewPatch(req *http.Request) (map[string]any, error) {
	var body struct {
		Rating  *int16  `json:"rating"`
		Comment *string `json:"comment"`
	}
	if err := DecodeJSON(req, &body); err != nil {
		return nil, err
	}
	patch := Patch{}
	patch.SetInt16("rating", body.Rating)
	patch.SetString("comment", body.Comment)
	if patch.Empty() {
		return nil, errEmptyPatch()
	}
	return patch, nil
}
