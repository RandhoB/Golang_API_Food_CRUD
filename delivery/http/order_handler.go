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

// Create godoc
// @Summary      Buat pesanan baru
// @Description  Memasukkan data pesanan baru ke sistem
// @Tags         orders
// @Accept       json
// @Produce      json
// @Param        order  body      object  true  "Data Pesanan"
// @Success      201    {object}  domain.Order
// @Failure      400    {object}  map[string]interface{}
// @Failure      500    {object}  map[string]interface{}
// @Security     BearerAuth
// @Router       /api/v1/orders [post]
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

// GetByUserID godoc
// @Summary      Histori pesanan User
// @Description  Mengambil semua histori pesanan milik user yang sedang login
// @Tags         orders
// @Accept       json
// @Produce      json
// @Param        page   query     int  false  "Halaman" default(1)
// @Param        limit  query     int  false  "Batas jumlah data" default(10)
// @Success      200    {array}   domain.Order
// @Failure      500    {object}  map[string]interface{}
// @Security     BearerAuth
// @Router       /api/v1/orders [get]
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

// UpdateStatus godoc
// @Summary      Update status pesanan
// @Description  Mengubah status pesanan berdasarkan ID
// @Tags         orders
// @Accept       json
// @Produce      json
// @Param        id      path      int     true  "Order ID"
// @Param        status  body      object  true  "Status Baru"
// @Success      200     {object}  map[string]interface{}
// @Failure      400     {object}  map[string]interface{}
// @Failure      500     {object}  map[string]interface{}
// @Security     BearerAuth
// @Router       /api/v1/orders/{id}/status [put]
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
