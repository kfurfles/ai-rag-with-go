package types

// ErrorResponse representa uma resposta de erro
type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

// ErrorDetail contém detalhes do erro
type ErrorDetail struct {
	Message string `json:"message"`
	Type    string `json:"type"`
	Code    string `json:"code,omitempty"`
}
