package handler

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ntx/be-test/response"
	"github.com/redis/go-redis/v9"
)

// DO NOT MODIFY — struct and constructor are final.
type WalletHandler struct {
	db  *pgxpool.Pool
	rdb *redis.Client
}

// DO NOT MODIFY
func NewWalletHandler(db *pgxpool.Pool, rdb *redis.Client) *WalletHandler {
	return &WalletHandler{db: db, rdb: rdb}
}

// GET /wallet/balance  [JWT]
// Response 200: {"status":true,"data":{"balance":50000,"user_id":"..."}}
func (h *WalletHandler) GetBalance(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	response.Error(w, http.StatusNotImplemented, "not implemented")
}

// POST /wallet/topup  [JWT]
// Body: {"amount":50000}
// Response 200: {"status":true,"data":{"balance":100000,"topup_amount":50000}}
func (h *WalletHandler) Topup(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	response.Error(w, http.StatusNotImplemented, "not implemented")
}

// POST /payment/:order_id/pay  [JWT]
// Requires header: X-Idempotency-Key: <uuid>
// Response 200: {"status":true,"data":{"order_id":"...","amount_paid":30000,"remaining_balance":70000}}
// Response 400: {"status":false,"message":"insufficient balance"}
// Response 409: {"status":false,"message":"payment in progress, try again"}
// Response 422: {"status":false,"message":"missing X-Idempotency-Key header"}
func (h *WalletHandler) Pay(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	response.Error(w, http.StatusNotImplemented, "not implemented")
}
