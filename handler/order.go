package handler

import (
	"context"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ntx/be-test/response"
	"github.com/redis/go-redis/v9"
)

// DO NOT MODIFY — struct and constructor are final.
type OrderHandler struct {
	db  *pgxpool.Pool
	rdb *redis.Client
}

// DO NOT MODIFY
func NewOrderHandler(db *pgxpool.Pool, rdb *redis.Client) *OrderHandler {
	return &OrderHandler{db: db, rdb: rdb}
}

// POST /orders  [JWT, role: customer]
// Body: {"restaurant_id":"...","items":[{"menu_item_id":"...","quantity":2}]}
// Response 201: {"status":true,"data":{"id":"...","status":"pending","total_price":30000}}
// Response 400: {"status":false,"message":"insufficient stock"}
// Response 429: {"status":false,"message":"rate limit exceeded"}
func (h *OrderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	response.Error(w, http.StatusNotImplemented, "not implemented")
}

// GET /orders?page=1&per_page=10  [JWT]
// Response 200: {"status":true,"data":[...],"metadata":{"page":1,"per_page":10,"total":5}}
func (h *OrderHandler) ListOrders(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	response.Error(w, http.StatusNotImplemented, "not implemented")
}

// GET /orders/:id  [JWT]
// Response 200: {"status":true,"data":{"id":"...","status":"pending|processing|done|cancelled","total_price":...}}
func (h *OrderHandler) GetOrder(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	response.Error(w, http.StatusNotImplemented, "not implemented")
}

// GET /orders/:id/items?page=1&per_page=10  [JWT]
// Response 200: {"status":true,"data":[...],"metadata":{"page":1,"per_page":10,"total":3}}
func (h *OrderHandler) GetOrderItems(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	response.Error(w, http.StatusNotImplemented, "not implemented")
}

// DELETE /orders/:id  [JWT]
// Response 200: {"status":true,"data":{"message":"cancelled"}}
// Response 400: {"status":false,"message":"order cannot be cancelled"}
func (h *OrderHandler) CancelOrder(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	response.Error(w, http.StatusNotImplemented, "not implemented")
}

// GET /orders/export  [JWT]
// Response headers: Content-Type: text/csv, Content-Disposition: attachment; filename="orders.csv"
func (h *OrderHandler) ExportOrders(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	response.Error(w, http.StatusNotImplemented, "not implemented")
}

// GET /orders/{id}/stream  [JWT]
// Server-Sent Events — streams order status changes until "done" or "cancelled"
// Response headers: Content-Type: text/event-stream, Cache-Control: no-cache, Connection: keep-alive
func (h *OrderHandler) StreamOrder(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	response.Error(w, http.StatusNotImplemented, "not implemented")
}

// StartWorker runs a background goroutine that processes orders from the Redis queue.
// It must respect ctx cancellation for graceful shutdown.
func StartWorker(ctx context.Context, db *pgxpool.Pool, rdb *redis.Client) {
	// TODO: implement
}
