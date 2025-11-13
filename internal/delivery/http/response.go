package http

// APIResponse represents a standardized API response
type APIResponse struct {
	StatusCode int         `json:"status_code"`
	Message    string      `json:"message,omitempty"`
	Data       interface{} `json:"data,omitempty"`
	Error      string      `json:"error,omitempty"`
}

// SuccessResponse creates a success response
func SuccessResponse(statusCode int, message string, data interface{}) APIResponse {
	return APIResponse{
		StatusCode: statusCode,
		Message:    message,
		Data:       data,
	}
}

// ErrorResponseData creates an error response
func ErrorResponseData(statusCode int, errorMsg string) APIResponse {
	return APIResponse{
		StatusCode: statusCode,
		Error:      errorMsg,
	}
}
