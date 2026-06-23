package dto

type APIResponse struct {
	Data  any    `json:"data,omitempty"`
	Error string `json:"error,omitempty"`
}

type HealthResponse struct {
	Status string `json:"status"`
}
