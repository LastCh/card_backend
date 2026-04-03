package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"lab2/internal/models"
	"lab2/internal/repository"
	"lab2/internal/service"
)

type KeyHandler struct {
	service *service.KeyService
}

func NewKeyHandler(keyService *service.KeyService) *KeyHandler {
	return &KeyHandler{service: keyService}
}

func (h *KeyHandler) List(w http.ResponseWriter, r *http.Request) {
	keys, err := h.service.List(r.Context())
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to list keys")
		return
	}

	writeJSON(w, http.StatusOK, keys)
}

func (h *KeyHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "keyID")
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	key, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeJSONError(w, http.StatusNotFound, "key not found")
			return
		}

		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, key)
}

func (h *KeyHandler) Create(w http.ResponseWriter, r *http.Request) {
	var payload models.CardKey
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid json body")
		return
	}

	created, err := h.service.Create(r.Context(), payload)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, created)
}

func (h *KeyHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "keyID")
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	var payload models.CardKey
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid json body")
		return
	}

	payload.ID = id
	updated, err := h.service.Update(r.Context(), payload)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeJSONError(w, http.StatusNotFound, "key not found")
			return
		}

		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, updated)
}

func (h *KeyHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "keyID")
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.service.Delete(r.Context(), id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeJSONError(w, http.StatusNotFound, "key not found")
			return
		}

		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}
