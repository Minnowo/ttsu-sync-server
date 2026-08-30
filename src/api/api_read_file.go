package api

import (
	"database/sql"
	"errors"
	"net/http"
	"os"
	"ttsu-server/src/database"

	"github.com/gorilla/mux"
	"github.com/rs/zerolog/log"
)

func (this *TsuApi) ReadFileData(w http.ResponseWriter, r *http.Request) {

	userID, ok := UserIDFromContext(r.Context())

	if !ok {
		Unauthorized(w)
		return
	}

	vars := mux.Vars(r)

	fileId, ok := vars["fileId"]

	if !ok {
		Done(w, http.StatusBadRequest, "file ID must be provided")
		return
	}

	fileID, err := database.StringToNodeID(fileId)

	if err != nil {
		Done(w, http.StatusBadRequest, "invalid file ID")
		return
	}

	var node database.NodeTable

	err = this.SqliteDb.LoadNodeByID(r.Context(), this.SqliteDb.Sqlx(), userID, fileID, &node)

	if err != nil {

		if errors.Is(err, sql.ErrNoRows) {
			NotFound(w)
		} else {
			log.Error().Err(err).Msg("error reading file metadata")
			Done(w, http.StatusInternalServerError, "error reading file metadata")
		}

		return
	}

	if node.Path == "" {
		Done(w, http.StatusBadRequest, "the provided FileID is a folder, not a file")
		return
	}

	data, err := os.ReadFile(node.Path)

	if err != nil {
		Done(w, http.StatusInternalServerError, "error reading file from disk")
		return
	}

	w.Write(data)
}
