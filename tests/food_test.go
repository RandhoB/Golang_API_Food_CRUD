package test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestFoodAPI menguji CRUD makanan termasuk hak akses (Authorization) dan fungsionalitas pagination.
func TestFoodAPI(t *testing.T) {
	db := SetupTestDB()
	router := SetupTestRouter(db)

	// Helper to get token
	getToken := func() string {
		payload := map[string]string{
			"name":     "Admin",
			"email":    "admin@example.com",
			"password": "password123",
		}
		jsonPayload, _ := json.Marshal(payload)
		req, _ := http.NewRequest("POST", "/api/v1/register", bytes.NewBuffer(jsonPayload))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(httptest.NewRecorder(), req)

		loginPayload := map[string]string{
			"email":    "admin@example.com",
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

	t.Run("Create Food Success", func(t *testing.T) {
		// Skenario: Menambah menu makanan dengan token yang valid. (Ekspektasi: 201 Created)
		ClearDatabase(db)
		token := getToken()

		payload := map[string]interface{}{
			"name":        "Burger",
			"description": "Delicious Beef Burger",
			"price":       50000,
		}
		jsonPayload, _ := json.Marshal(payload)

		req, _ := http.NewRequest("POST", "/api/v1/foods", bytes.NewBuffer(jsonPayload))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusCreated, w.Code)
		assert.Contains(t, w.Body.String(), "Burger")
	})

	t.Run("Create Food Unauthorized", func(t *testing.T) {
		// Skenario: Menambah makanan tanpa menyertakan Header Authorization. (Ekspektasi: 401 Unauthorized)
		ClearDatabase(db)
		payload := map[string]interface{}{
			"name":  "Pizza",
			"price": 80000,
		}
		jsonPayload, _ := json.Marshal(payload)

		req, _ := http.NewRequest("POST", "/api/v1/foods", bytes.NewBuffer(jsonPayload))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("Get All Foods with Pagination", func(t *testing.T) {
		// Skenario: Mengambil daftar makanan dengan batasan jumlah (Limit). (Ekspektasi: Total data yang kembali sesuai limit)
		ClearDatabase(db)
		token := getToken()

		// Add 5 foods
		for i := 1; i <= 5; i++ {
			payload := map[string]interface{}{
				"name":        "Food",
				"description": "Desc",
				"price":       1000 * float64(i),
			}
			jsonPayload, _ := json.Marshal(payload)
			req, _ := http.NewRequest("POST", "/api/v1/foods", bytes.NewBuffer(jsonPayload))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+token)
			router.ServeHTTP(httptest.NewRecorder(), req)
		}

		// Test pagination: limit 2
		req, _ := http.NewRequest("GET", "/api/v1/foods?page=1&limit=2", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var foods []map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &foods)
		assert.Equal(t, 2, len(foods))
	})
}
