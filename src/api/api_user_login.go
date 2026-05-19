package api

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"ttsu-server/src/database"

	"github.com/rs/zerolog/log"
	"golang.org/x/crypto/bcrypt"
)

func (this *TsuApi) Login(w http.ResponseWriter, r *http.Request) {

	r.Body = http.MaxBytesReader(w, r.Body, 4096)

	if err := r.ParseMultipartForm(4096); err != nil {
		Done(w, http.StatusBadRequest, "failed to parse form")
		return
	}

	username := strings.TrimSpace(r.PostFormValue("username"))
	password := r.PostFormValue("password")

	log.Info().Str("usr", username).Str("pas", password).Msg("api login")

	if username == "" || password == "" {
		Done(w, http.StatusBadRequest, "username and password are required")
		return
	}

	var user database.UserTable

	if err := this.SqliteDb.LoadUserByName(r.Context(), this.SqliteDb.Sqlx(), username, &user); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			Unauthorized(w)
			return
		}
		Done(w, http.StatusInternalServerError, "error looking up user")
		return
	}

	if err := bcrypt.CompareHashAndPassword(user.Password, []byte(password)); err != nil {
		Unauthorized(w)
		return
	}

	token := buildToken(user.ID)

	http.SetCookie(w, &http.Cookie{
		Name:     authCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	})

	Ok(w)
}
