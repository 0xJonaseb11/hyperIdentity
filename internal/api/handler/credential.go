package handler

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"time"

	"github.com/0xJonaseb11/hyperIdentity/internal/api/dto"
	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/credential"
	"github.com/0xJonaseb11/hyperIdentity/internal/client/service"
)

type CredentialHandler struct {
	service *service.CredentialService
}

func NewCredentialHandler(svc *service.CredentialService) *CredentialHandler {
	return &CredentialHandler{service: svc}
}

func (h *CredentialHandler) Get(w http.ResponseWriter, r *http.Request) {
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

func (h *CredentialHandler) Issue(w http.ResponseWriter, r *http.Request) {
	var req dto.IssueCredentialRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	item := &credential.Credential{
		ID:            req.ID,
		HolderDID:     req.HolderDID,
		IssuerDID:     req.IssuerDID,
		Type:          req.Type,
		Status:        "ACTIVE",
		IssuedAt:      time.Now().Unix(),
		DocumentHash:  req.DocumentHash,
		HolderCountry: req.HolderCountry,
		IssuerCountry: req.IssuerCountry,
	}

	var document []byte
	if req.DocumentBase64 != "" {
		decoded, err := base64.StdEncoding.DecodeString(req.DocumentBase64)
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		if len(decoded) > maxDocumentBytes {
			writeError(w, http.StatusBadRequest, errDocumentTooLarge)
			return
		}
		document = decoded
	}

	issued, err := h.service.Issue(r.Context(), item, document)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	writeJSON(w, http.StatusCreated, dto.APIResponse{Data: issued})
}

func (h *CredentialHandler) DisclosureProof(w http.ResponseWriter, r *http.Request) {
	batchID := r.URL.Query().Get("batchId")
	if batchID == "" {
		writeError(w, http.StatusBadRequest, fmt.Errorf("batchId query parameter is required"))
		return
	}

	leafIndex := 0
	if raw := r.URL.Query().Get("leafIndex"); raw != "" {
		if _, err := fmt.Sscanf(raw, "%d", &leafIndex); err != nil {
			writeError(w, http.StatusBadRequest, fmt.Errorf("invalid leafIndex"))
			return
		}
	}

	proof, err := h.service.GetDisclosureProof(r.Context(), batchID, leafIndex)
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}

	writeJSON(w, http.StatusOK, dto.APIResponse{Data: proof})
}
