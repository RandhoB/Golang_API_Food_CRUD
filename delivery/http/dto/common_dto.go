package dto

// ErrorResponse mendefinisikan struktur standar untuk respon error API.
type ErrorResponse struct {
	Error string `json:"error" example:"pesan error di sini"`
}

// MessageResponse mendefinisikan struktur standar untuk respon sukses berupa pesan.
type MessageResponse struct {
	Message string `json:"message" example:"operasi berhasil dilakukan"`
}
