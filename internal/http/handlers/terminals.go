package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"lab2/internal/models"
	"lab2/internal/repository"
	"lab2/internal/service"
)

type TerminalHandler struct {
	service *service.TerminalService
}

func NewTerminalHandler(terminalService *service.TerminalService) *TerminalHandler {
	return &TerminalHandler{service: terminalService}
}

func (h *TerminalHandler) List(w http.ResponseWriter, r *http.Request) {
	terminals, err := h.service.List(r.Context())
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to list terminals")
		return
	}

	writeJSON(w, http.StatusOK, terminals)
}

func (h *TerminalHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "terminalID")
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	terminal, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeJSONError(w, http.StatusNotFound, "terminal not found")
			return
		}

		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, terminal)
}

func (h *TerminalHandler) Create(w http.ResponseWriter, r *http.Request) {
	var payload models.Terminal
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

func (h *TerminalHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "terminalID")
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	var payload models.Terminal
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid json body")
		return
	}

	payload.ID = id
	updated, err := h.service.Update(r.Context(), payload)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeJSONError(w, http.StatusNotFound, "terminal not found")
			return
		}

		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, updated)
}

func (h *TerminalHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "terminalID")
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.service.Delete(r.Context(), id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeJSONError(w, http.StatusNotFound, "terminal not found")
			return
		}

		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func parseIDParam(r *http.Request, name string) (int64, error) {
	raw := chi.URLParam(r, name)
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("invalid id parameter")
	}

	return id, nil
}
