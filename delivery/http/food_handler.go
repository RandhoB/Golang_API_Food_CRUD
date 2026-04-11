package http

import (
	"net/http"
	"strconv"

	"github.com/RandhoB/Golang_API_Food_CRUD/delivery/http/dto"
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

// Create godoc
// @Summary      Tambah Food baru
// @Description  Memasukkan menu makanan baru ke dalam sistem
// @Tags         foods
// @Accept       json
// @Produce      json
// @Param        food  body      domain.Food  true  "Data Makanan"
// @Success      201   {object}  domain.Food
// @Failure      400   {object}  dto.ErrorResponse
// @Failure      401   {object}  dto.ErrorResponse
// @Failure      500   {object}  dto.ErrorResponse
// @Security     BearerAuth
// @Router       /api/v1/foods [post]
func (h *foodHandler) Create(c *gin.Context) {
	var food domain.Food
	if err := c.ShouldBindJSON(&food); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: err.Error()})
		return
	}

	if err := h.foodUsecase.Create(c.Request.Context(), &food); err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusCreated, food)
}

// GetAll godoc
// @Summary      Daftar menu makanan
// @Description  Mengambil semua daftar menu makanan dengan pagination
// @Tags         foods
// @Accept       json
// @Produce      json
// @Param        page   query     int  false  "Halaman" default(1)
// @Param        limit  query     int  false  "Batas jumlah data" default(10)
// @Success      200    {array}   domain.Food
// @Failure      500    {object}  dto.ErrorResponse
// @Router       /api/v1/foods [get]
func (h *foodHandler) GetAll(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset := (page - 1) * limit

	foods, err := h.foodUsecase.GetAll(c.Request.Context(), limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, foods)
}

// GetByID godoc
// @Summary      Detail menu makanan
// @Description  Mendapatkan informasi detail satu menu makanan
// @Tags         foods
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "Food ID"
// @Success      200  {object}  domain.Food
// @Failure      404  {object}  dto.ErrorResponse
// @Router       /api/v1/foods/{id} [get]
func (h *foodHandler) GetByID(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	food, err := h.foodUsecase.GetByID(c.Request.Context(), uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "food not found"})
		return
	}
	c.JSON(http.StatusOK, food)
}

// Update godoc
// @Summary      Update menu makanan
// @Description  Mengupdate data makanan berdasarkan ID
// @Tags         foods
// @Accept       json
// @Produce      json
// @Param        id    path      int          true  "Food ID"
// @Param        food  body      domain.Food  true  "Update Data Makanan"
// @Success      200   {object}  domain.Food
// @Failure      400   {object}  dto.ErrorResponse
// @Failure      401   {object}  dto.ErrorResponse
// @Failure      500   {object}  dto.ErrorResponse
// @Security     BearerAuth
// @Router       /api/v1/foods/{id} [put]
func (h *foodHandler) Update(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var food domain.Food
	if err := c.ShouldBindJSON(&food); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: err.Error()})
		return
	}
	food.ID = uint(id)

	if err := h.foodUsecase.Update(c.Request.Context(), &food); err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, food)
}

// Delete godoc
// @Summary      Hapus menu makanan
// @Description  Menghapus menu makanan berdasarkan ID
// @Tags         foods
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "Food ID"
// @Success      200  {object}  dto.MessageResponse
// @Failure      401  {object}  dto.ErrorResponse
// @Failure      500  {object}  dto.ErrorResponse
// @Security     BearerAuth
// @Router       /api/v1/foods/{id} [delete]
func (h *foodHandler) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := h.foodUsecase.Delete(c.Request.Context(), uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, dto.MessageResponse{Message: "food deleted successfully"})
}
