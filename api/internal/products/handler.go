package products

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func ListHandler(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rows, err := db.Query(r.Context(), `SELECT id,sku,name,description,price_cents,currency,stock FROM products WHERE active=true ORDER BY id DESC LIMIT 50`)
		if err != nil {
			http.Error(w, "db error", 500)
			return
		}
		defer rows.Close()
		type P struct {
			ID                               int64
			SKU, Name, Description, Currency string
			PriceCents, Stock                int
		}
		var out []P
		for rows.Next() {
			var p P
			if err := rows.Scan(&p.ID, &p.SKU, &p.Name, &p.Description, &p.PriceCents, &p.Currency, &p.Stock); err != nil {
				http.Error(w, "scan", 500)
				return
			}
			out = append(out, p)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(out)
	}
}

func GetHandler(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
		row := db.QueryRow(r.Context(), `SELECT id,sku,name,description,price_cents,currency,stock FROM products WHERE id=$1`, id)
		type P struct {
			ID                               int64
			SKU, Name, Description, Currency string
			PriceCents, Stock                int
		}
		var p P
		if err := row.Scan(&p.ID, &p.SKU, &p.Name, &p.Description, &p.PriceCents, &p.Currency, &p.Stock); err != nil {
			http.Error(w, "not found", 404)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(p)
	}
}
