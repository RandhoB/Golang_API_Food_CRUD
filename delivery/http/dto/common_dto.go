package dto

// ErrorResponse mendefinisikan struktur standar untuk respon error API.
type ErrorResponse struct {
	Error string `json:"error" example:"Bad Request"`
}

// MessageResponse mendefinisikan struktur standar untuk respon sukses berupa pesan.
type MessageResponse struct {
	Message string `json:"message" example:"Success"`
}
