package auth

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/thejpness/ecomm/internal/config"
	"golang.org/x/crypto/bcrypt"
)

type creds struct{ Email, Password string }

func RegisterHandler(db *pgxpool.Pool, cfg config.Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in creds
		json.NewDecoder(r.Body).Decode(&in)
		if len(in.Password) < 8 || in.Email == "" {
			http.Error(w, "bad input", 400)
			return
		}
		hash, _ := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
		_, err := db.Exec(r.Context(), `INSERT INTO users (email,password_hash) VALUES ($1,$2)`, in.Email, string(hash))
		if err != nil {
			http.Error(w, "email exists?", 409)
			return
		}
		w.WriteHeader(201)
	}
}

func LoginHandler(db *pgxpool.Pool, cfg config.Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in creds
		json.NewDecoder(r.Body).Decode(&in)
		row := db.QueryRow(r.Context(), `SELECT id,password_hash FROM users WHERE email=$1`, in.Email)
		var id int64
		var hash string
		if err := row.Scan(&id, &hash); err != nil {
			http.Error(w, "invalid", 401)
			return
		}
		if bcrypt.CompareHashAndPassword([]byte(hash), []byte(in.Password)) != nil {
			http.Error(w, "invalid", 401)
			return
		}

		token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"sub": id,
			"exp": time.Now().Add(24 * time.Hour).Unix(),
		})
		signed, _ := token.SignedString([]byte(cfg.JWTSecret))

		c := &http.Cookie{
			Name:     "ecomm_jwt",
			Value:    signed,
			Path:     "/",
			HttpOnly: true,
			Secure:   cfg.CookieSecure,
			SameSite: http.SameSiteLaxMode,
			Domain:   cfg.CookieDomain,
			MaxAge:   86400,
		}
		http.SetCookie(w, c)
		w.WriteHeader(204)
	}
}

func LogoutHandler(cfg config.Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		http.SetCookie(w, &http.Cookie{
			Name: "ecomm_jwt", Value: "", Path: "/", MaxAge: -1,
			HttpOnly: true, Secure: cfg.CookieSecure, SameSite: http.SameSiteLaxMode, Domain: cfg.CookieDomain,
		})
		w.WriteHeader(204)
	}
}

// Middleware and helper
func JWTMiddleware(cfg config.Config) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c, err := r.Cookie("ecomm_jwt")
			if err != nil {
				http.Error(w, "unauth", 401)
				return
			}
			t, err := jwt.Parse(c.Value, func(t *jwt.Token) (interface{}, error) {
				if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, os.ErrPermission
				}
				return []byte(cfg.JWTSecret), nil
			})
			if err != nil || !t.Valid {
				http.Error(w, "unauth", 401)
				return
			}
			claims, _ := t.Claims.(jwt.MapClaims)
			sub, _ := claims["sub"].(float64)
			ctx := context.WithValue(r.Context(), "uid", int64(sub))
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func AuthRequired(cfg config.Config, h func(http.ResponseWriter, *http.Request, int64)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		val := r.Context().Value("uid")
		id, ok := val.(int64)
		if !ok {
			http.Error(w, "unauth", 401)
			return
		}
		h(w, r, id)
	}
}

// subtleCompare is an example if you ever need constant-time compare on header CSRF tokens
func subtleCompare(a, b string) bool { return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1 }
