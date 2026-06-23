package handler

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ntx/be-test/response"
	"github.com/redis/go-redis/v9"
)

// DO NOT MODIFY — struct and constructor are final.
type RestaurantHandler struct {
	db  *pgxpool.Pool
	rdb *redis.Client
}

// DO NOT MODIFY
func NewRestaurantHandler(db *pgxpool.Pool, rdb *redis.Client) *RestaurantHandler {
	return &RestaurantHandler{db: db, rdb: rdb}
}

// GET /health
// Response 200: {"status":true,"data":{"status":"ok","db":"ok","redis":"ok"}}
// Response 503: {"status":false,"message":"db error"} or {"status":false,"message":"redis error"}
func (h *RestaurantHandler) Health(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	response.Error(w, http.StatusNotImplemented, "not implemented")
}

// GET /profile  [JWT required]
// Response 200: {"status":true,"data":{"id":"...","email":"...","name":"...","role":"..."}}
func (h *RestaurantHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	response.Error(w, http.StatusNotImplemented, "not implemented")
}

// PUT /profile  [JWT required]
// Body: {"name":"..."}
// Response 200: {"status":true,"data":{"id":"...","email":"...","name":"...","role":"..."}}
func (h *RestaurantHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	response.Error(w, http.StatusNotImplemented, "not implemented")
}

// GET /restaurants?page=1&per_page=10
// Response 200: {"status":true,"data":[...],"metadata":{"page":1,"per_page":10,"total":25}}
func (h *RestaurantHandler) ListRestaurants(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	response.Error(w, http.StatusNotImplemented, "not implemented")
}

// GET /restaurants/:id
// Response 200: {"status":true,"data":{"id":"...","name":"...","address":"...","is_open":true,"owner_id":"..."}}
func (h *RestaurantHandler) GetRestaurant(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	response.Error(w, http.StatusNotImplemented, "not implemented")
}

// GET /restaurants/:id/menu?page=1&per_page=10
// Response 200: {"status":true,"data":[...],"metadata":{"page":1,"per_page":10,"total":6}}
func (h *RestaurantHandler) GetMenu(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	response.Error(w, http.StatusNotImplemented, "not implemented")
}

// GET /menu/:id
// Response 200: {"status":true,"data":{"id":"...","name":"...","price":15000,"stock":10,"restaurant_id":"..."}}
func (h *RestaurantHandler) GetMenuItem(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	response.Error(w, http.StatusNotImplemented, "not implemented")
}

// POST /restaurants  [JWT, role: owner]
// Body: {"name":"...","address":"..."}
// Response 201: {"status":true,"data":{"id":"...","name":"...","address":"...","owner_id":"..."}}
func (h *RestaurantHandler) CreateRestaurant(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	response.Error(w, http.StatusNotImplemented, "not implemented")
}

// PUT /restaurants/:id  [JWT, role: owner]
// Body: {"name":"...","address":"...","is_open":true}
// Response 200: {"status":true,"data":{updated restaurant object}}
func (h *RestaurantHandler) UpdateRestaurant(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	response.Error(w, http.StatusNotImplemented, "not implemented")
}

// DELETE /restaurants/:id  [JWT, role: owner]
// Response 200: {"status":true,"data":{"message":"deleted"}}
func (h *RestaurantHandler) DeleteRestaurant(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	response.Error(w, http.StatusNotImplemented, "not implemented")
}

// POST /restaurants/:id/menu  [JWT, role: owner]
// Body: {"name":"...","price":15000,"stock":10}
// Response 201: {"status":true,"data":{"id":"...","name":"...","price":15000,"stock":10}}
func (h *RestaurantHandler) CreateMenuItem(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	response.Error(w, http.StatusNotImplemented, "not implemented")
}

// PUT /menu/:id  [JWT, role: owner]
// Body: {"name":"...","price":15000}
// Response 200: {"status":true,"data":{updated menu item object}}
func (h *RestaurantHandler) UpdateMenuItem(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	response.Error(w, http.StatusNotImplemented, "not implemented")
}

// DELETE /menu/:id  [JWT, role: owner]
// Response 200: {"status":true,"data":{"message":"deleted"}}
func (h *RestaurantHandler) DeleteMenuItem(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	response.Error(w, http.StatusNotImplemented, "not implemented")
}

// POST /menu/:id/image  [JWT, role: owner]
// Accepts multipart/form-data with field "image" (JPEG or PNG, max 2 MB)
// Response 200: {"status":true,"data":{"url":"/uploads/{menu_id}.{ext}"}}
// Response 400: {"status":false,"message":"invalid file type"}
func (h *RestaurantHandler) UploadMenuImage(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	response.Error(w, http.StatusNotImplemented, "not implemented")
}

// PUT /restaurants/:id/menu/bulk-price  [JWT, role: owner]
// Body: [{"id":"...","price":15000},...]
// Response 200: {"status":true,"data":{"updated":3}}
func (h *RestaurantHandler) BulkUpdatePrice(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	response.Error(w, http.StatusNotImplemented, "not implemented")
}

// PUT /menu/:id/stock  [JWT, role: owner]
// Body: {"stock":20}
// Response 200: {"status":true,"data":{"id":"...","stock":20}}
func (h *RestaurantHandler) UpdateStock(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	response.Error(w, http.StatusNotImplemented, "not implemented")
}
