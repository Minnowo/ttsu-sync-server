package api

import (
	"net/http"
	"os"
	"ttsu-server/src/database"

	"github.com/gorilla/mux"
	"github.com/rs/zerolog/log"
)

func (this *TsuApi) DeletePath(w http.ResponseWriter, r *http.Request) {

	userID, ok := UserIDFromContext(r.Context())

	if !ok {
		Unauthorized(w)
		return
	}

	vars := mux.Vars(r)

	idToDelete, ok := vars["id"]

	if !ok {
		Done(w, http.StatusBadRequest, "no ID given")
		return
	}

	nodeID, err := database.StringToNodeID(idToDelete)

	if err != nil {
		Done(w, http.StatusBadRequest, "invalid ID")
		return
	}

	var deleted []database.NodeTable

	err = this.SqliteDb.DeleteNodeByID(r.Context(), this.SqliteDb.Sqlx(), userID, nodeID, &deleted)

	if err != nil {
		Done(w, http.StatusInternalServerError, "error while deleting node")
		return
	}

	for _, node := range deleted {

		if node.Path != "" {

			err := os.Remove(node.Path)

			log.Info().Err(err).Str("path", node.Path).Msg("deleting file")
		}
	}

	Ok(w)
}
