package test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestUserAPI melakukan serangkaian pengujian integrasi pada endpoint pendaftaran dan aktivitas login.
func TestUserAPI(t *testing.T) {
	db := SetupTestDB()
	router := SetupTestRouter(db)

	t.Run("Register Success", func(t *testing.T) {
		// Skenario: Mendaftarkan user baru dengan data valid. (Ekspektasi: 201 Created)
		ClearDatabase(db)
		payload := map[string]string{
			"name":     "Test User",
			"email":    "test@example.com",
			"password": "password123",
		}
		jsonPayload, _ := json.Marshal(payload)

		req, _ := http.NewRequest("POST", "/api/v1/register", bytes.NewBuffer(jsonPayload))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusCreated, w.Code)
		assert.Contains(t, w.Body.String(), "user registered successfully")
	})

	t.Run("Register Duplicate Email", func(t *testing.T) {
		// Skenario: Mendaftarkan email yang sudah ada. (Ekspektasi: 400/500 Bad Request)
		ClearDatabase(db)
		// Register first time
		payload := map[string]string{
			"name":     "User 1",
			"email":    "duplicate@example.com",
			"password": "password123",
		}
		jsonPayload, _ := json.Marshal(payload)
		req1, _ := http.NewRequest("POST", "/api/v1/register", bytes.NewBuffer(jsonPayload))
		req1.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(httptest.NewRecorder(), req1)

		// Register second time with same email
		req2, _ := http.NewRequest("POST", "/api/v1/register", bytes.NewBuffer(jsonPayload))
		req2.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req2)

		assert.NotEqual(t, http.StatusCreated, w.Code)
		assert.Contains(t, w.Body.String(), "error")
	})

	t.Run("Login Success", func(t *testing.T) {
		// Skenario: Login dengan kredensial yang benar. (Ekspektasi: 200 OK + Token)
		ClearDatabase(db)
		// Register
		payload := map[string]string{
			"name":     "Login User",
			"email":    "login@example.com",
			"password": "password123",
		}
		jsonPayload, _ := json.Marshal(payload)
		reqReg, _ := http.NewRequest("POST", "/api/v1/register", bytes.NewBuffer(jsonPayload))
		reqReg.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(httptest.NewRecorder(), reqReg)

		// Login
		loginPayload := map[string]string{
			"email":    "login@example.com",
			"password": "password123",
		}
		jsonLogin, _ := json.Marshal(loginPayload)
		reqLogin, _ := http.NewRequest("POST", "/api/v1/login", bytes.NewBuffer(jsonLogin))
		reqLogin.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, reqLogin)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), "token")
	})

	t.Run("Login Wrong Password", func(t *testing.T) {
		// Skenario: Login dengan password salah. (Ekspektasi: 401 Unauthorized)
		ClearDatabase(db)
		// Register
		payload := map[string]string{
			"email":    "wrongpass@example.com",
			"password": "password123",
		}
		jsonPayload, _ := json.Marshal(payload)
		reqReg, _ := http.NewRequest("POST", "/api/v1/register", bytes.NewBuffer(jsonPayload))
		reqReg.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(httptest.NewRecorder(), reqReg)

		// Login with wrong pass
		loginPayload := map[string]string{
			"email":    "wrongpass@example.com",
			"password": "wrongpassword",
		}
		jsonLogin, _ := json.Marshal(loginPayload)
		reqLogin, _ := http.NewRequest("POST", "/api/v1/login", bytes.NewBuffer(jsonLogin))
		reqLogin.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, reqLogin)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
		assert.Contains(t, w.Body.String(), "invalid email or password")
	})
}
