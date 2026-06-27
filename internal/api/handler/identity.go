package handler

import (
	"net/http"

	"github.com/0xJonaseb11/hyperIdentity/internal/api/dto"
	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/identity"
	"github.com/0xJonaseb11/hyperIdentity/internal/client/service"
)

type IdentityHandler struct {
	service *service.IdentityService
}

func NewIdentityHandler(svc *service.IdentityService) *IdentityHandler {
	return &IdentityHandler{service: svc}
}

func (h *IdentityHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		writeError(w, http.StatusBadRequest, errMissingID)
		return
	}

	item, err := h.service.Get(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}

	writeJSON(w, http.StatusOK, dto.APIResponse{Data: item})
}

func (h *IdentityHandler) Issue(w http.ResponseWriter, r *http.Request) {
	var req dto.IssueIdentityRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	input := &identity.IssueInput{
		ID:             req.ID,
		LegalName:      identity.LegalName{GivenNames: req.GivenNames, FamilyName: req.FamilyName},
		BirthDate:      req.BirthDate,
		Nationality:    req.Nationality,
		IssuingCountry: req.IssuingCountry,
		Status:         "ACTIVE",
	}

	item, err := h.service.Issue(r.Context(), input)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	writeJSON(w, http.StatusCreated, dto.APIResponse{Data: item})
}

func (h *IdentityHandler) Erase(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		writeError(w, http.StatusBadRequest, errMissingID)
		return
	}

	item, err := h.service.Erase(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	writeJSON(w, http.StatusOK, dto.APIResponse{Data: item})
}
