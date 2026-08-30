package api

import (
	"net/http"
	"ttsu-server/src/database"
)

func (this *TsuApi) ListAPIKeys(w http.ResponseWriter, r *http.Request) {

	user, ok := UserFromContext(r.Context())
	if !ok {
		Unauthorized(w)
		return
	}

	var keys []database.UserKeyInfo

	if err := this.SqliteDb.ListUserKeys(r.Context(), this.SqliteDb.Sqlx(), user.ID, &keys); err != nil {
		Done(w, http.StatusInternalServerError, "failed to load keys")
		return
	}

	WriteJSONArr(w, keys)
}
