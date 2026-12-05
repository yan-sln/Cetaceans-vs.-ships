package api

// CommandResponse est la réponse commune des commandes REST.
type CommandResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

type ParameterRequest struct {
	Value any `json:"value"`
}
