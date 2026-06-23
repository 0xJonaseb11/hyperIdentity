package handler

import "net/http"

type VerificationHandler struct{}

func NewVerificationHandler() *VerificationHandler {
	return &VerificationHandler{}
}

func (h *VerificationHandler) NotImplemented(w http.ResponseWriter, _ *http.Request) {
	http.Error(w, "not implemented", http.StatusNotImplemented)
}
