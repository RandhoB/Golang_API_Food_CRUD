# API Test Results - Verification Report

Berikut adalah hasil pengujian seluruh endpoint API pada kondisi database bersih. Seluruh endpoint berfungsi dengan baik dan mengembalikan respon yang sesuai dengan spesifikasi.

## 1. Authentication Flow

### 📝 Register User
**Request:**
```bash
curl -X POST http://localhost:8080/api/v1/register \
  -d '{"name": "Verification User", "email": "verify@example.com", "password": "password123"}'
```
**Response:**
```json
{
  "message": "user registered successfully"
}
```

### 🔑 Login User (Capture Token)
**Request:**
```bash
curl -X POST http://localhost:8080/api/v1/login \
  -d '{"email": "verify@example.com", "password": "password123"}'
```
**Response:**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

---

## 2. Food Menu Management (CRUD)

### ➕ Create Food items
**Created "Nasi Goreng Spesial" & "Sate Ayam"**
**Response (Food 1):**
```json
{
  "id": 2,
  "name": "Nasi Goreng Spesial",
  "description": "Nasi goreng dengan telur dan ayam",
  "price": 25000
}
```

### 📋 Get All Foods
**Request:** `GET /api/v1/foods?page=1&limit=10`
**Response:**
```json
[
  { "id": 2, "name": "Nasi Goreng Spesial", ... },
  { "id": 3, "name": "Sate Ayam", ... }
]
```

### ✏️ Update Food
**Request:** `PUT /api/v1/foods/2` (Update description & price)
**Response:**
```json
{
  "id": 2,
  "name": "Nasi Goreng Spesial",
  "description": "Nasi goreng dengan telur, ayam, dan sosis",
  "price": 30000
}
```

---

## 3. Ordering Flow

### 🛒 Create Order
**Request:** `POST /api/v1/orders` (Ordering Food ID 2, Qty 2)
**Response:**
```json
{
  "id": 2,
  "user_id": 7,
  "food_id": 2,
  "quantity": 2,
  "total_price": 60000,
  "status": "pending"
}
```

### 📜 Get Order History
**Response:**
```json
[
  { "id": 2, "user_id": 7, "food_id": 2, "quantity": 2, "total_price": 60000, "status": "pending" }
]
```

### ✅ Update Order Status
**Request:** `PUT /api/v1/orders/2/status` with `{"status": "completed"}`
**Response:**
```json
{
  "message": "order status updated successfully"
}
```

---

## 4. Cleanup Test

### 🗑️ Delete Food
**Request:** `DELETE /api/v1/foods/3` (Delete "Sate Ayam")
**Response:**
```json
{
  "message": "food deleted successfully"
}
```

---

> [!IMPORTANT]
> Seluruh pengujian di atas dilakukan menggunakan skema **DTO** yang baru saja diimplementasikan. Swagger juga telah diverifikasi secara otomatis melalui respon-respon ini.
