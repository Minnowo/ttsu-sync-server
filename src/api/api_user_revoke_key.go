package api

import (
	"encoding/json"
	"net/http"
	"strings"
)

func (this *TsuApi) RevokeAPIKey(w http.ResponseWriter, r *http.Request) {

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

	deleted, err := this.SqliteDb.DeleteUserKeyByName(r.Context(), this.SqliteDb.Sqlx(), user.ID, name)

	if err != nil {
		Done(w, http.StatusInternalServerError, "failed to revoke key")
		return
	}

	if deleted == 0 {
		NotFound(w)
		return
	}

	Ok(w)
}
