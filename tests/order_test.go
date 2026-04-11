package test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestOrderAPI menguji alur pembuatan pesanan dan verifikasi perhitungan harga otomatis.
func TestOrderAPI(t *testing.T) {
	db := SetupTestDB()
	router := SetupTestRouter(db)

	// Helper to get token
	getToken := func() string {
		payload := map[string]string{
			"name":     "Customer",
			"email":    "customer@example.com",
			"password": "password123",
		}
		jsonPayload, _ := json.Marshal(payload)
		req, _ := http.NewRequest("POST", "/api/v1/register", bytes.NewBuffer(jsonPayload))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(httptest.NewRecorder(), req)

		loginPayload := map[string]string{
			"email":    "customer@example.com",
			"password": "password123",
		}
		jsonLogin, _ := json.Marshal(loginPayload)
		reqLogin, _ := http.NewRequest("POST", "/api/v1/login", bytes.NewBuffer(jsonLogin))
		reqLogin.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, reqLogin)

		var resp map[string]string
		json.Unmarshal(w.Body.Bytes(), &resp)
		return resp["token"]
	}

	t.Run("Create Order Success & Calculation Check", func(t *testing.T) {
		// Skenario: Membuat pesanan dan memastikan TotalPrice = (Quantity x FoodPrice). (Ekspektasi: 201 Created + TotalPrice akurat)
		ClearDatabase(db)
		token := getToken()

		// 1. Create a food first
		foodPayload := map[string]interface{}{
			"name":  "Pizza",
			"description": "Tasty",
			"price": 100000,
		}
		jsonFood, _ := json.Marshal(foodPayload)
		reqFood, _ := http.NewRequest("POST", "/api/v1/foods", bytes.NewBuffer(jsonFood))
		reqFood.Header.Set("Content-Type", "application/json")
		reqFood.Header.Set("Authorization", "Bearer "+token)
		wFood := httptest.NewRecorder()
		router.ServeHTTP(wFood, reqFood)
		
		var food map[string]interface{}
		json.Unmarshal(wFood.Body.Bytes(), &food)
		foodID := uint(food["id"].(float64))

		// 2. Create Order
		orderPayload := map[string]interface{}{
			"food_id":  foodID,
			"quantity": 3,
		}
		jsonOrder, _ := json.Marshal(orderPayload)
		reqOrder, _ := http.NewRequest("POST", "/api/v1/orders", bytes.NewBuffer(jsonOrder))
		reqOrder.Header.Set("Content-Type", "application/json")
		reqOrder.Header.Set("Authorization", "Bearer "+token)
		wOrder := httptest.NewRecorder()
		router.ServeHTTP(wOrder, reqOrder)

		assert.Equal(t, http.StatusCreated, wOrder.Code)
		
		var order map[string]interface{}
		json.Unmarshal(wOrder.Body.Bytes(), &order)
		assert.Equal(t, float64(300000), order["total_price"])
		assert.Equal(t, "pending", order["status"])
	})

	t.Run("Get Order History", func(t *testing.T) {
		// Skenario: Mengambil histori pesanan milik pengguna yang sedang login. (Ekspektasi: 200 OK)
		ClearDatabase(db)
		token := getToken()

		// Create an order history
		reqOrder, _ := http.NewRequest("GET", "/api/v1/orders", nil)
		reqOrder.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, reqOrder)

		assert.Equal(t, http.StatusOK, w.Code)
	})
}
