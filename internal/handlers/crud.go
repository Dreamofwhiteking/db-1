package handlers

import (
	"net/http"

	"github.com/Dreamofwhiteking/db-1/internal/repository"
)

// Decoder превращает тело http-запроса в набор значений колонок таблицы.
type Decoder func(*http.Request) (map[string]any, error)

// Resource - generic CRUD поверх одной таблицы.
//
// Один и тот же код обслуживает Create/Read/Patch/Delete для всех простых
// сущностей системы; специфика (bрони, тарифы, связи) вынесена в отдельные
// хендлеры.
type Resource[T any] struct {
	api          *API
	entity       repository.Entity[T]
	decodeCreate Decoder
	decodePatch  Decoder
}

// NewResource создаёт CRUD-ресурс для сущности.
func NewResource[T any](
	api *API,
	entity repository.Entity[T],
	decodeCreate Decoder,
	decodePatch Decoder,
) *Resource[T] {
	return &Resource[T]{
		api:          api,
		entity:       entity,
		decodeCreate: decodeCreate,
		decodePatch:  decodePatch,
	}
}

// Register вешает на mux полный набор CRUD-роутов.
//
// collection - путь коллекции (например "/api/v1/hotels"),
// item - путь элемента с шаблоном "{id}" (например "/api/v1/hotels/{id}").
func (r *Resource[T]) Register(mux *http.ServeMux, collection, item string) {
	mux.HandleFunc("GET "+collection, r.List)
	mux.HandleFunc("POST "+collection, r.Create)
	mux.HandleFunc("GET "+item, r.Read)
	mux.HandleFunc("PATCH "+item, r.Patch)
	mux.HandleFunc("PUT "+item, r.Patch)
	mux.HandleFunc("DELETE "+item, r.Delete)
}

// List возвращает все строки таблицы.
func (r *Resource[T]) List(w http.ResponseWriter, req *http.Request) {
	items, err := r.entity.GetAll(req.Context(), r.api.DB())
	if err != nil {
		WriteError(w, r.api.Logger(), err)
		return
	}
	WriteJSON(w, http.StatusOK, items)
}

// Create вставляет новую строку.
func (r *Resource[T]) Create(w http.ResponseWriter, req *http.Request) {
	values, err := r.decodeCreate(req)
	if err != nil {
		WriteError(w, r.api.Logger(), err)
		return
	}

	item, err := r.entity.Insert(req.Context(), r.api.DB(), values)
	if err != nil {
		WriteError(w, r.api.Logger(), err)
		return
	}
	WriteJSON(w, http.StatusCreated, item)
}

// Read возвращает строку по идентификатору.
func (r *Resource[T]) Read(w http.ResponseWriter, req *http.Request) {
	id, err := PathInt64(req, "id")
	if err != nil {
		WriteError(w, r.api.Logger(), err)
		return
	}

	item, err := r.entity.GetByID(req.Context(), r.api.DB(), id)
	if err != nil {
		WriteError(w, r.api.Logger(), err)
		return
	}
	WriteJSON(w, http.StatusOK, item)
}

// Patch частично обновляет строку.
func (r *Resource[T]) Patch(w http.ResponseWriter, req *http.Request) {
	id, err := PathInt64(req, "id")
	if err != nil {
		WriteError(w, r.api.Logger(), err)
		return
	}

	values, err := r.decodePatch(req)
	if err != nil {
		WriteError(w, r.api.Logger(), err)
		return
	}

	item, err := r.entity.Update(req.Context(), r.api.DB(), id, values)
	if err != nil {
		WriteError(w, r.api.Logger(), err)
		return
	}
	WriteJSON(w, http.StatusOK, item)
}

// Delete удаляет строку.
func (r *Resource[T]) Delete(w http.ResponseWriter, req *http.Request) {
	id, err := PathInt64(req, "id")
	if err != nil {
		WriteError(w, r.api.Logger(), err)
		return
	}

	if err := r.entity.Delete(req.Context(), r.api.DB(), id); err != nil {
		WriteError(w, r.api.Logger(), err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
