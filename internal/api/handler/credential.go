package handler

import "net/http"

type CredentialHandler struct{}

func NewCredentialHandler() *CredentialHandler {
	return &CredentialHandler{}
}

func (h *CredentialHandler) NotImplemented(w http.ResponseWriter, _ *http.Request) {
	http.Error(w, "not implemented", http.StatusNotImplemented)
}
