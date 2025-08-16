package cart

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func userID(r *http.Request) int64 {
	v := r.Context().Value("uid")
	if v == nil {
		return 0
	}
	return v.(int64)
}

func AddItemHandler(db *pgxpool.Pool) http.HandlerFunc {
	type inT struct {
		ProductID int64
		Quantity  int
	}
	return func(w http.ResponseWriter, r *http.Request) {
		var in inT
		json.NewDecoder(r.Body).Decode(&in)
		uid := userID(r)
		if uid == 0 {
			http.Error(w, "unauth", 401)
			return
		}
		var cartID int64
		err := db.QueryRow(r.Context(), `INSERT INTO carts (user_id) VALUES ($1)
			ON CONFLICT DO NOTHING RETURNING id`, uid).Scan(&cartID)
		if err != nil {
			// cart may already exist; fetch
			_ = db.QueryRow(r.Context(), `SELECT id FROM carts WHERE user_id=$1 AND checked_out_at IS NULL`, uid).Scan(&cartID)
		}
		_, err = db.Exec(r.Context(), `
			INSERT INTO cart_items (cart_id, product_id, quantity) VALUES ($1,$2,$3)
			ON CONFLICT (cart_id, product_id) DO UPDATE SET quantity = cart_items.quantity + EXCLUDED.quantity
		`, cartID, in.ProductID, in.Quantity)
		if err != nil {
			http.Error(w, "db", 500)
			return
		}
		w.WriteHeader(204)
	}
}

func RemoveItemHandler(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uid := userID(r)
		if uid == 0 {
			http.Error(w, "unauth", 401)
			return
		}
		var cartID int64
		if err := db.QueryRow(r.Context(), `SELECT id FROM carts WHERE user_id=$1 AND checked_out_at IS NULL`, uid).Scan(&cartID); err != nil {
			http.Error(w, "not found", 404)
			return
		}
		pid, _ := strconv.ParseInt(chi.URLParam(r, "productID"), 10, 64)
		_, err := db.Exec(r.Context(), `DELETE FROM cart_items WHERE cart_id=$1 AND product_id=$2`, cartID, pid)
		if err != nil {
			http.Error(w, "db", 500)
			return
		}
		w.WriteHeader(204)
	}
}

func GetHandler(db *pgxpool.Pool) http.HandlerFunc {
	type Item struct {
		ProductID  int64
		Quantity   int
		Name       string
		PriceCents int
		Currency   string
	}
	return func(w http.ResponseWriter, r *http.Request) {
		uid := userID(r)
		if uid == 0 {
			http.Error(w, "unauth", 401)
			return
		}
		var cartID int64
		if err := db.QueryRow(r.Context(), `SELECT id FROM carts WHERE user_id=$1 AND checked_out_at IS NULL`, uid).Scan(&cartID); err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"items":[],"total_cents":0,"currency":"GBP"}`))
			return
		}
		rows, err := db.Query(r.Context(), `
			SELECT ci.product_id, ci.quantity, p.name, p.price_cents, p.currency
			FROM cart_items ci JOIN products p ON p.id=ci.product_id
			WHERE ci.cart_id=$1`, cartID)
		if err != nil {
			http.Error(w, "db", 500)
			return
		}
		defer rows.Close()
		var items []Item
		var total int
		var curr string = "GBP"
		for rows.Next() {
			var it Item
			if err := rows.Scan(&it.ProductID, &it.Quantity, &it.Name, &it.PriceCents, &it.Currency); err != nil {
				http.Error(w, "scan", 500)
				return
			}
			items = append(items, it)
			total += it.PriceCents * it.Quantity
			curr = it.Currency
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"items": items, "total_cents": total, "currency": curr})
	}
}
