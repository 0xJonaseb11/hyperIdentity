package handler

import (
	"net/http"

	"github.com/0xJonaseb11/hyperIdentity/internal/api/dto"
	"github.com/0xJonaseb11/hyperIdentity/internal/client/service"
)

type JurisdictionHandler struct {
	service *service.JurisdictionService
}

func NewJurisdictionHandler(svc *service.JurisdictionService) *JurisdictionHandler {
	return &JurisdictionHandler{service: svc}
}

func (h *JurisdictionHandler) List(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, dto.APIResponse{Data: h.service.SupportedCountries()})
}

func (h *JurisdictionHandler) Validate(w http.ResponseWriter, r *http.Request) {
	var req dto.ValidateJurisdictionsRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	results, err := h.service.Validate(r.Context(), req.IdentityID, req.CountryCodes)
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}

	writeJSON(w, http.StatusOK, dto.APIResponse{Data: results})
}
