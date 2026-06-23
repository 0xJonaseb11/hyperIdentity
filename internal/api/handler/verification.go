package handler

import (
	"net/http"

	"github.com/0xJonaseb11/hyperIdentity/internal/api/dto"
	"github.com/0xJonaseb11/hyperIdentity/internal/client/service"
)

type VerificationHandler struct {
	service *service.VerificationService
}

func NewVerificationHandler(svc *service.VerificationService) *VerificationHandler {
	return &VerificationHandler{service: svc}
}

func (h *VerificationHandler) Verify(w http.ResponseWriter, r *http.Request) {
	var req dto.VerifyIdentityRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	result, err := h.service.Verify(r.Context(), req.IdentityID)
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}

	writeJSON(w, http.StatusOK, dto.APIResponse{Data: result})
}
