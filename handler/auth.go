package handler

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ntx/be-test/config"
	"github.com/ntx/be-test/response"
	"github.com/redis/go-redis/v9"
)

// DO NOT MODIFY — struct and constructor are final.
type AuthHandler struct {
	db  *pgxpool.Pool
	rdb *redis.Client
	cfg *config.Config
}

// DO NOT MODIFY
func NewAuthHandler(db *pgxpool.Pool, rdb *redis.Client, cfg *config.Config) *AuthHandler {
	return &AuthHandler{db: db, rdb: rdb, cfg: cfg}
}

// POST /auth/register
// Body: {"email":"...","password":"...","name":"...","role":"customer|owner"}
// Response 201: {"status":true,"data":{"id":"...","email":"...","name":"...","role":"..."}}
// Response 409: {"status":false,"message":"email already registered"}
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	response.Error(w, http.StatusNotImplemented, "not implemented")
}

// POST /auth/login
// Body: {"email":"...","password":"..."}
// Response 200: {"status":true,"data":{"token":"<jwt>","user":{"id":"...","email":"...","role":"..."}}}
// Response 401: {"status":false,"message":"invalid credentials"}
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	response.Error(w, http.StatusNotImplemented, "not implemented")
}

// POST /auth/logout  [JWT required]
// Response 200: {"status":true,"data":{"message":"logged out"}}
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	response.Error(w, http.StatusNotImplemented, "not implemented")
}
