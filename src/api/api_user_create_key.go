package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"ttsu-server/src/database"
	"ttsu-server/src/database/sqlite"
)

func (this *TsuApi) CreateAPIKey(w http.ResponseWriter, r *http.Request) {

	user, ok := UserFromContext(r.Context())
	if !ok {
		Unauthorized(w)
		return
	}

	var payload struct {
		Name string `json:"name"`
	}

	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		Done(w, http.StatusBadRequest, "failed to decode json")
		return
	}

	name := strings.TrimSpace(payload.Name)

	if name == "" {
		Done(w, http.StatusBadRequest, "name is required")
		return
	}

	token := buildToken(user.ID)

	key := &database.UserKeyTable{
		ID:    user.ID,
		Token: []byte(token),
		Name:  name,
	}

	if err := this.SqliteDb.AddUserKey(r.Context(), this.SqliteDb.Sqlx(), key); err != nil {
		if sqlite.SQLiteErrorConstraintUnique.Is(err) {
			Done(w, http.StatusConflict, "a key with this name already exists")
			return
		}

		Done(w, http.StatusInternalServerError, "failed to save key")
		return
	}

	WriteJson(w, struct {
		Token string `json:"token"`
		Name  string `json:"name"`
	}{
		Token: token,
		Name:  name,
	})
}
