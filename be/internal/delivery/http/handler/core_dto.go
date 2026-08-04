package handler

// APIResponse Standard Response Structure
type APIResponse struct {
	Status  int         `json:"status" example:"200"`
	Message string      `json:"message" example:"Operation successful"`
	Data    interface{} `json:"data,omitempty"`
}

// ErrorResponse Standard Error Structure
type ErrorResponse struct {
	Error string `json:"error" example:"Invalid request payload"`
}
