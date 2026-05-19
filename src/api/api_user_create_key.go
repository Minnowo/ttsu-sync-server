package api

import (
	"net/http"
	"ttsu-server/src/database"
)

func (this *TsuApi) CreateAPIKey(w http.ResponseWriter, r *http.Request) {

	user, ok := UserFromContext(r.Context())
	if !ok {
		Unauthorized(w)
		return
	}

	token := buildToken(user.ID)

	key := &database.UserKeyTable{
		ID:    user.ID,
		Token: []byte(token),
	}

	if err := this.SqliteDb.AddUserKey(r.Context(), this.SqliteDb.Sqlx(), key); err != nil {
		Done(w, http.StatusInternalServerError, "failed to save key")
		return
	}

	WriteJson(w, struct {
		Token string `json:"token"`
	}{
		Token: token,
	})
}
