// internal/http/routes.go
package httpx

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/go-chi/httprate"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/thejpness/ecomm/internal/auth"
	"github.com/thejpness/ecomm/internal/cart"
	"github.com/thejpness/ecomm/internal/config"
	"github.com/thejpness/ecomm/internal/products"
)

func Router(cfg config.Config, db *pgxpool.Pool) http.Handler {
	r := chi.NewRouter()

	r.Use(httprate.LimitByIP(100, httprate.PerMinute(1)))
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   cfg.CORSOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		w.Write([]byte("ok"))
	})

	// auth
	r.Post("/api/auth/register", auth.RegisterHandler(db, cfg))
	r.Post("/api/auth/login", auth.LoginHandler(db, cfg))
	r.Post("/api/auth/logout", auth.LogoutHandler(cfg))
	r.Get("/api/auth/me", auth.AuthRequired(cfg, func(w http.ResponseWriter, r *http.Request, uid int64) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"user_id":` + strconv.FormatInt(uid, 10) + `}`))
	}))

	// products
	r.Get("/api/products", products.ListHandler(db))
	r.Get("/api/products/{id}", products.GetHandler(db))

	// cart (requires auth)
	r.Group(func(pr chi.Router) {
		pr.Use(auth.JWTMiddleware(cfg))
		pr.Post("/api/cart/items", cart.AddItemHandler(db))
		pr.Delete("/api/cart/items/{productID}", cart.RemoveItemHandler(db))
		pr.Get("/api/cart", cart.GetHandler(db))
	})

	return r
}
