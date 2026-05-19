package api

import (
	"context"
	"crypto/subtle"
	"database/sql"
	"errors"
	"net/http"
	"time"
	"ttsu-server/src/config"
	"ttsu-server/src/database"

	"github.com/rs/zerolog"
)

type contextKey int

const (
	contextKeyUser contextKey = iota
	contextKeyUserID
)

func UserFromContext(ctx context.Context) (*database.UserTable, bool) {
	u, ok := ctx.Value(contextKeyUser).(*database.UserTable)
	return u, ok
}

func UserIDFromContext(ctx context.Context) (int64, bool) {
	id, ok := ctx.Value(contextKeyUserID).(int64)
	return id, ok
}

func (this *TsuApi) APIKeyMiddleware(next http.Handler) http.Handler {

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		_, bearer, ok := r.BasicAuth()
		if !ok || bearer == "" {
			Unauthorized(w)
			return
		}

		userID, err := parseToken(bearer)
		if err != nil {
			Unauthorized(w)
			return
		}

		ok, err = this.SqliteDb.HasUserKey(r.Context(), this.SqliteDb.Sqlx(), userID, []byte(bearer))
		if err != nil {
			Done(w, http.StatusInternalServerError, "error validating key")
			return
		}
		if !ok {
			Unauthorized(w)
			return
		}

		ctx := context.WithValue(r.Context(), contextKeyUserID, userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (this *TsuApi) AuthMiddleware(next http.Handler) http.Handler {

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		cookie, err := r.Cookie(authCookieName)
		if err != nil {
			Unauthorized(w)
			return
		}

		userID, err := parseToken(cookie.Value)
		if err != nil {
			Unauthorized(w)
			return
		}

		var user database.UserTable

		if err := this.SqliteDb.LoadUserByID(r.Context(), this.SqliteDb.Sqlx(), userID, &user); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				Unauthorized(w)
				return
			}
			Done(w, http.StatusInternalServerError, "error resolving user")
			return
		}

		ctx := context.WithValue(r.Context(), contextKeyUser, &user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func Cors(next http.Handler) http.Handler {

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func BasicAuth(username, password, realm string) func(http.Handler) http.Handler {

	return func(next http.Handler) http.Handler {

		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			u, p, ok := r.BasicAuth()

			if config.RequireAuth {

				if !ok ||
					subtle.ConstantTimeCompare([]byte(u), []byte(username)) != 1 ||
					subtle.ConstantTimeCompare([]byte(p), []byte(password)) != 1 {
					w.Header().Set("WWW-Authenticate", `Basic realm="`+realm+`"`)
					Unauthorized(w)
					return
				}
			}

			next.ServeHTTP(w, r)
		})
	}
}

// responseWriter wraps http.ResponseWriter so we can capture status codes
type responseWriter struct {
	http.ResponseWriter
	status int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.status = code
	rw.ResponseWriter.WriteHeader(code)
}

func LoggingMiddleware(logger zerolog.Logger) func(http.Handler) http.Handler {

	return func(next http.Handler) http.Handler {

		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			start := time.Now()

			rw := &responseWriter{
				ResponseWriter: w,
				status:         http.StatusOK, // default
			}

			next.ServeHTTP(rw, r)

			duration := time.Since(start)

			logger.Info().
				Str("method", r.Method).
				Str("path", r.URL.Path).
				Int("status", rw.status).
				Dur("duration", duration).
				Str("remote_addr", r.RemoteAddr).
				Msg("http request")
		})
	}
}
