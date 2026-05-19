package api

import (
	"context"
	"net/http"
	"ttsu-server/src/database"

	"github.com/gorilla/mux"
	"github.com/vinovest/sqlx"
)

func (this *TsuApi) ListDirectoryFiles(w http.ResponseWriter, r *http.Request) {

	vars := mux.Vars(r)

	folderId, ok := vars["folderId"]

	if !ok {
		Done(w, http.StatusBadRequest, "folder ID must be provided")
		return
	}

	folderUUID, err := database.StringToNodeID(folderId)

	if err != nil {
		Done(w, http.StatusBadRequest, "invalid folder ID")
		return
	}

	var children []database.NodeTable

	err = this.SqliteDb.Transact(r.Context(), func(ctx context.Context, tx sqlx.Queryable) error {

		var parentID *int64

		// root UUID (all zeros) maps to NULL parent — no lookup needed
		if folderUUID != database.GetRootID() {

			var folder database.NodeTable

			if err := this.SqliteDb.LoadNodeByUUID(ctx, tx, folderUUID, &folder); err != nil {
				return err
			}

			parentID = &folder.ID
		}

		return this.SqliteDb.LoadChildNodes(ctx, tx, parentID, &children)
	})

	if err != nil {
		Done(w, http.StatusInternalServerError, "error listing directory")
		return
	}

	WriteJson(w, children)
}
