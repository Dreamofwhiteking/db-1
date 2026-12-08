package handlers

import (
	"net/http"

	"github.com/Dreamofwhiteking/db-1/internal/repository"
)

type Decoder func(*http.Request) (map[string]any, error)

type Resource[T any] struct {
	api          *API
	entity       repository.Entity[T]
	decodeCreate Decoder
	decodePatch  Decoder
}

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

func (r *Resource[T]) Register(mux *http.ServeMux, collection, item string) {
	mux.HandleFunc("GET "+collection, r.List)
	mux.HandleFunc("POST "+collection, r.Create)
	mux.HandleFunc("GET "+item, r.Read)
	mux.HandleFunc("PATCH "+item, r.Patch)
	mux.HandleFunc("PUT "+item, r.Patch)
	mux.HandleFunc("DELETE "+item, r.Delete)
}

func (r *Resource[T]) List(w http.ResponseWriter, req *http.Request) {
	items, err := r.entity.GetAll(req.Context(), r.api.DB())
	if err != nil {
		WriteError(w, r.api.Logger(), err)
		return
	}
	WriteJSON(w, http.StatusOK, items)
}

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
