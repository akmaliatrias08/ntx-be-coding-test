// =============================================================================
// DO NOT MODIFY THIS FILE — all routes are final.
// =============================================================================
package routes

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ntx/be-test/config"
	"github.com/ntx/be-test/handler"
	"github.com/ntx/be-test/middleware"
	"github.com/redis/go-redis/v9"
)

func NewRouter(db *pgxpool.Pool, rdb *redis.Client, cfg *config.Config) http.Handler {
	authH := handler.NewAuthHandler(db, rdb, cfg)
	restH := handler.NewRestaurantHandler(db, rdb)
	orderH := handler.NewOrderHandler(db, rdb)
	walletH := handler.NewWalletHandler(db, rdb)

	r := chi.NewRouter()
	r.Use(chimiddleware.Logger)
	r.Use(chimiddleware.Recoverer)

	// static
	r.Handle("/uploads/*", http.StripPrefix("/uploads/", http.FileServer(http.Dir("uploads"))))

	// public
	r.Get("/health", restH.Health)
	r.Post("/auth/register", authH.Register)
	r.Post("/auth/login", authH.Login)
	r.Get("/restaurants", restH.ListRestaurants)
	r.Get("/restaurants/{id}", restH.GetRestaurant)
	r.Get("/restaurants/{id}/menu", restH.GetMenu)
	r.Get("/menu/{id}", restH.GetMenuItem)

	// JWT required
	r.Group(func(r chi.Router) {
		r.Use(middleware.JWT(cfg.JWTSecret, rdb))

		r.Post("/auth/logout", authH.Logout)
		r.Get("/profile", restH.GetProfile)
		r.Put("/profile", restH.UpdateProfile)

		// owner only
		r.Group(func(r chi.Router) {
			r.Use(middleware.RequireRole("owner"))
			r.Post("/restaurants", restH.CreateRestaurant)
			r.Put("/restaurants/{id}", restH.UpdateRestaurant)
			r.Delete("/restaurants/{id}", restH.DeleteRestaurant)
			r.Post("/restaurants/{id}/menu", restH.CreateMenuItem)
			r.Put("/menu/{id}", restH.UpdateMenuItem)
			r.Delete("/menu/{id}", restH.DeleteMenuItem)
			r.Put("/menu/{id}/stock", restH.UpdateStock)
			r.Post("/menu/{id}/image", restH.UploadMenuImage)
			r.Put("/restaurants/{id}/menu/bulk-price", restH.BulkUpdatePrice)
		})

		// customer only
		r.Group(func(r chi.Router) {
			r.Use(middleware.RequireRole("customer"))
			r.Post("/orders", orderH.CreateOrder)
		})

		r.Get("/orders", orderH.ListOrders)
		r.Get("/orders/export", orderH.ExportOrders)
		r.Get("/orders/{id}", orderH.GetOrder)
		r.Get("/orders/{id}/items", orderH.GetOrderItems)
		r.Get("/orders/{id}/stream", orderH.StreamOrder)
		r.Delete("/orders/{id}", orderH.CancelOrder)

		r.Get("/wallet/balance", walletH.GetBalance)
		r.Post("/wallet/topup", walletH.Topup)
		r.Post("/payment/{order_id}/pay", walletH.Pay)
	})

	return r
}
