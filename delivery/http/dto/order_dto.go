package dto

// CreateOrderRequest mendefinisikan struktur input untuk membuat pesanan baru.
type CreateOrderRequest struct {
	FoodID   uint `json:"food_id" binding:"required" example:"1"`
	Quantity int  `json:"quantity" binding:"required,gt=0" example:"2"`
}

// UpdateOrderStatusRequest mendefinisikan struktur input untuk memperbarui status pesanan.
type UpdateOrderStatusRequest struct {
	Status string `json:"status" binding:"required" example:"completed"`
}
