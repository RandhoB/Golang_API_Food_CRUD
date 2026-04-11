package http

import (
	"net/http"
	"strconv"

	"github.com/RandhoB/Golang_API_Food_CRUD/domain"
	"github.com/gin-gonic/gin"
)

// orderHandler menangani rute HTTP untuk proses pemesanan makanan.
type orderHandler struct {
	orderUsecase domain.OrderUsecase
}

// NewOrderHandler mendaftarkan rute pemesanan. Semua rute di sini diproteksi oleh JWT.
func NewOrderHandler(r *gin.Engine, u domain.OrderUsecase, authMiddleware gin.HandlerFunc) {
	handler := &orderHandler{u}

	protected := r.Group("/api/v1/orders")
	protected.Use(authMiddleware)
	{
		protected.POST("", handler.Create)
		protected.GET("", handler.GetByUserID)
		protected.PUT("/:id/status", handler.UpdateStatus)
	}
}

// Create menangani pembuatan pesanan baru oleh pengguna.
// UserID diambil secara otomatis dari token JWT yang sudah divalidasi oleh middleware.
func (h *orderHandler) Create(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)

	var input struct {
		FoodID   uint `json:"food_id" binding:"required"`
		Quantity int  `json:"quantity" binding:"required,gt=0"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	order, err := h.orderUsecase.Create(c.Request.Context(), userID, input.FoodID, input.Quantity)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, order)
}

// GetByUserID mengambil semua riwayat pesanan milik pengguna yang sedang login.
func (h *orderHandler) GetByUserID(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset := (page - 1) * limit

	orders, err := h.orderUsecase.GetByUserID(c.Request.Context(), userID, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, orders)
}

// UpdateStatus menangani perubahan status pesanan berdasarkan ID yang diberikan melalui path parameter.
func (h *orderHandler) UpdateStatus(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var input struct {
		Status string `json:"status" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.orderUsecase.UpdateStatus(c.Request.Context(), uint(id), input.Status); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "order status updated successfully"})
}
