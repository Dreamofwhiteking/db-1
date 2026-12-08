// Package api собирает http-приложение: маршруты и middleware.
package api

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/Dreamofwhiteking/db-1/internal/handlers"
)

// Application - http-приложение сервиса.
type Application struct {
	api    *handlers.API
	logger *slog.Logger
}

// NewApplication создаёт приложение.
func NewApplication(api *handlers.API, logger *slog.Logger) *Application {
	return &Application{api: api, logger: logger}
}

// Routes возвращает http.Handler со всеми маршрутами сервиса.
//
// Используется роутер стандартной библиотеки (Go 1.22+): в шаблонах
// поддерживаются метод и параметры вида {id}.
func (a *Application) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", a.api.HealthCheck)

	// Справочники.
	handlers.NewHotelChainsResource(a.api).Register(mux,
		"/api/v1/hotel-chains", "/api/v1/hotel-chains/{id}")
	handlers.NewCountriesResource(a.api).Register(mux,
		"/api/v1/countries", "/api/v1/countries/{id}")
	handlers.NewCitiesResource(a.api).Register(mux,
		"/api/v1/cities", "/api/v1/cities/{id}")
	handlers.NewAmenitiesResource(a.api).Register(mux,
		"/api/v1/amenities", "/api/v1/amenities/{id}")
	handlers.NewRoomTypesResource(a.api).Register(mux,
		"/api/v1/room-types", "/api/v1/room-types/{id}")

	// Отели, номера, гости, отзывы.
	handlers.NewHotelsResource(a.api).Register(mux,
		"/api/v1/hotels", "/api/v1/hotels/{id}")
	handlers.NewRoomsResource(a.api).Register(mux,
		"/api/v1/rooms", "/api/v1/rooms/{id}")
	handlers.NewGuestsResource(a.api).Register(mux,
		"/api/v1/guests", "/api/v1/guests/{id}")
	handlers.NewReviewsResource(a.api).Register(mux,
		"/api/v1/reviews", "/api/v1/reviews/{id}")

	// Связь «отель - удобство» (таблица hotel_amenities).
	hotelAmenities := handlers.NewHotelAmenities(a.api)
	mux.HandleFunc("GET /api/v1/hotels/{hotel_id}/amenities", hotelAmenities.List)
	mux.HandleFunc("POST /api/v1/hotels/{hotel_id}/amenities", hotelAmenities.Create)
	mux.HandleFunc("DELETE /api/v1/hotels/{hotel_id}/amenities/{amenity_id}", hotelAmenities.Delete)

	// Тарифы (составной первичный ключ).
	roomRates := handlers.NewRoomRates(a.api)
	mux.HandleFunc("POST /api/v1/room-rates", roomRates.Create)
	mux.HandleFunc("GET /api/v1/room-rates/{hotel_id}/{room_type_id}/{date}", roomRates.Read)
	mux.HandleFunc("PATCH /api/v1/room-rates/{hotel_id}/{room_type_id}/{date}", roomRates.Patch)
	mux.HandleFunc("PUT /api/v1/room-rates/{hotel_id}/{room_type_id}/{date}", roomRates.Patch)
	mux.HandleFunc("DELETE /api/v1/room-rates/{hotel_id}/{room_type_id}/{date}", roomRates.Delete)

	// Брони.
	bookings := handlers.NewBookings(a.api)
	mux.HandleFunc("GET /api/v1/bookings", bookings.List)
	mux.HandleFunc("POST /api/v1/bookings", bookings.Create)
	mux.HandleFunc("GET /api/v1/bookings/{id}", bookings.Read)
	mux.HandleFunc("PATCH /api/v1/bookings/{id}", bookings.Patch)
	mux.HandleFunc("PUT /api/v1/bookings/{id}", bookings.Patch)
	mux.HandleFunc("DELETE /api/v1/bookings/{id}", bookings.Delete)

	return a.withLogging(a.withRecovery(mux))
}

// withRecovery превращает панику в ответ 500 вместо падения процесса.
func (a *Application) withRecovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				a.logger.Error("паника при обработке запроса",
					slog.Any("panic", recovered),
					slog.String("path", r.URL.Path))
				http.Error(w, `{"error":"внутренняя ошибка сервера"}`, http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// withLogging пишет в лог метод, путь, код ответа и длительность.
func (a *Application) withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(recorder, r)
		a.logger.Info("http-запрос",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.Int("status", recorder.status),
			slog.Duration("duration", time.Since(started)))
	})
}

// statusRecorder запоминает код ответа для логов.
type statusRecorder struct {
	http.ResponseWriter
	status  int
	written bool
}

// WriteHeader запоминает первый отправленный код ответа.
func (r *statusRecorder) WriteHeader(status int) {
	if r.written {
		return
	}
	r.status = status
	r.written = true
	r.ResponseWriter.WriteHeader(status)
}
