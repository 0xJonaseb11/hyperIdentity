package handler

import (
	"net/http"
	"time"

	"github.com/0xJonaseb11/hyperIdentity/internal/api/dto"
	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/migration"
	"github.com/0xJonaseb11/hyperIdentity/internal/client/service"
)

type MigrationHandler struct {
	service *service.MigrationService
}

func NewMigrationHandler(svc *service.MigrationService) *MigrationHandler {
	return &MigrationHandler{service: svc}
}

func (h *MigrationHandler) Get(w http.ResponseWriter, r *http.Request) {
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

func (h *MigrationHandler) List(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	if status == "" {
		status = "PENDING"
	}

	items, err := h.service.ListByStatus(r.Context(), status)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	writeJSON(w, http.StatusOK, dto.APIResponse{Data: items})
}

func (h *MigrationHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req dto.RegisterMigrationRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	item := &migration.Migration{
		ID:            req.ID,
		IdentityDID:   req.IdentityDID,
		SourceCountry: req.SourceCountry,
		TargetCountry: req.TargetCountry,
		Version:       req.Version,
		Description:   req.Description,
		Status:        "PENDING",
		CreatedAt:     time.Now().Unix(),
	}

	registered, err := h.service.Register(r.Context(), item)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	writeJSON(w, http.StatusCreated, dto.APIResponse{Data: registered})
}

func (h *MigrationHandler) Apply(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		writeError(w, http.StatusBadRequest, errMissingID)
		return
	}

	applied, err := h.service.Apply(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	writeJSON(w, http.StatusOK, dto.APIResponse{Data: applied})
}

func (h *MigrationHandler) Endorsement(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		writeError(w, http.StatusBadRequest, errMissingID)
		return
	}

	orgs, err := h.service.GetEndorsementPolicy(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}

	writeJSON(w, http.StatusOK, dto.APIResponse{Data: orgs})
}

func (h *MigrationHandler) Fail(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		writeError(w, http.StatusBadRequest, errMissingID)
		return
	}

	failed, err := h.service.Fail(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	writeJSON(w, http.StatusOK, dto.APIResponse{Data: failed})
}
