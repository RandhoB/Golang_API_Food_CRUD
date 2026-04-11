package http

import (
	"net/http"

	"github.com/RandhoB/Golang_API_Food_CRUD/domain"
	"github.com/gin-gonic/gin"
)

// userHandler menangani request HTTP terkait User dan Autentikasi.
type userHandler struct {
	userUsecase domain.UserUsecase
}

// NewUserHandler mendaftarkan rute (routing) untuk Auth ke Gin Engine.
func NewUserHandler(r *gin.Engine, u domain.UserUsecase) {
	handler := &userHandler{u}

	r.POST("/api/v1/register", handler.Register)
	r.POST("/api/v1/login", handler.Login)
}

// Register menerima JSON data user baru lalu mengirimnya ke layer usecase.
func (h *userHandler) Register(c *gin.Context) {
	var user domain.User
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.userUsecase.Register(c.Request.Context(), &user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "user registered successfully"})
}

// Login menerima kredensial (email & password) dan mengembalikan token JWT jika valid.
func (h *userHandler) Login(c *gin.Context) {
	var input struct {
		Email    string `json:"email" binding:"required"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	token, err := h.userUsecase.Login(c.Request.Context(), input.Email, input.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": token})
}
