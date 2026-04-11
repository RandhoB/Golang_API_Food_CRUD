package http

import (
	"net/http"
	"strconv"

	"github.com/RandhoB/Golang_API_Food_CRUD/domain"
	"github.com/gin-gonic/gin"
)

// foodHandler mengelola komunikasi HTTP untuk fitur menu makanan.
type foodHandler struct {
	foodUsecase domain.FoodUsecase
}

// NewFoodHandler merakit rute API untuk makanan, memisahkan akses publik dan akses yang diproteksi JWT.
func NewFoodHandler(r *gin.Engine, u domain.FoodUsecase, authMiddleware gin.HandlerFunc) {
	handler := &foodHandler{u}

	// Route publik: Bisa diakses tanpa login
	r.GET("/api/v1/foods", handler.GetAll)
	r.GET("/api/v1/foods/:id", handler.GetByID)

	// Route terproteksi: Butuh token JWT (AuthMiddleware)
	protected := r.Group("/api/v1/foods")
	protected.Use(authMiddleware)
	{
		protected.POST("", handler.Create)
		protected.PUT("/:id", handler.Update)
		protected.DELETE("/:id", handler.Delete)
	}
}

// Create menangani penambahan menu makanan baru.
func (h *foodHandler) Create(c *gin.Context) {
	var food domain.Food
	if err := c.ShouldBindJSON(&food); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.foodUsecase.Create(c.Request.Context(), &food); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, food)
}

// GetAll mengambil semua daftar makanan dengan dukungan query params 'page' dan 'limit'.
func (h *foodHandler) GetAll(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset := (page - 1) * limit

	foods, err := h.foodUsecase.GetAll(c.Request.Context(), limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, foods)
}

// GetByID mengambil detail satu makanan berdasarkan ID yang dikirim melalui path parameter.
func (h *foodHandler) GetByID(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	food, err := h.foodUsecase.GetByID(c.Request.Context(), uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "food not found"})
		return
	}
	c.JSON(http.StatusOK, food)
}

// Update merubah data makanan yang sudah ada berdasarkan ID.
func (h *foodHandler) Update(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var food domain.Food
	if err := c.ShouldBindJSON(&food); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	food.ID = uint(id)

	if err := h.foodUsecase.Update(c.Request.Context(), &food); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, food)
}

// Delete menghapus data makanan dari sistem.
func (h *foodHandler) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := h.foodUsecase.Delete(c.Request.Context(), uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "food deleted successfully"})
}
