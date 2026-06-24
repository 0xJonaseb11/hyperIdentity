package handler

import (
	"io"
	"net/http"

	"github.com/0xJonaseb11/hyperIdentity/internal/api/dto"
	"github.com/0xJonaseb11/hyperIdentity/internal/client/service"
)

const maxDocumentBytes = 1 << 20

type DocumentHandler struct {
	service *service.DocumentService
}

func NewDocumentHandler(svc *service.DocumentService) *DocumentHandler {
	return &DocumentHandler{service: svc}
}

func (h *DocumentHandler) Store(w http.ResponseWriter, r *http.Request) {
	limited := http.MaxBytesReader(w, r.Body, maxDocumentBytes)
	defer func() { _ = limited.Close() }()

	data, err := io.ReadAll(limited)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	stored, err := h.service.Store(r.Context(), data)
	if err != nil {
		writeError(w, http.StatusBadGateway, err)
		return
	}

	writeJSON(w, http.StatusCreated, dto.APIResponse{Data: stored})
}
