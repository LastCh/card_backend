package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"lab2/internal/repository"
	"lab2/internal/service"
)

type TerminalAPIHandler struct {
	service *service.TerminalAPIService
}

func NewTerminalAPIHandler(terminalService *service.TerminalAPIService) *TerminalAPIHandler {
	return &TerminalAPIHandler{service: terminalService}
}

func (h *TerminalAPIHandler) AuthorizePayment(w http.ResponseWriter, r *http.Request) {
	var req service.TerminalPaymentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid json body")
		return
	}

	response, err := h.service.AuthorizePayment(r.Context(), req)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeJSONError(w, http.StatusNotFound, "terminal or card not found")
			return
		}
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, response)
}

func (h *TerminalAPIHandler) LoadKeys(w http.ResponseWriter, r *http.Request) {
	terminalSerial := r.URL.Query().Get("terminal_serial")
	keys, err := h.service.LoadKeys(r.Context(), terminalSerial)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeJSONError(w, http.StatusNotFound, "terminal not found")
			return
		}
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, keys)
}
