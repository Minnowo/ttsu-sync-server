package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"ttsu-server/src/database"

	"github.com/rs/zerolog/log"
	"github.com/vinovest/sqlx"
)

type CreateFolderResponse struct {
	FolderID string `json:"id"`
}

func (this *TsuApi) CreateFolder(w http.ResponseWriter, r *http.Request) {

	var payload struct {
		Name     string `json:"name"`
		Parent   string `json:"parent"`
		ReadOnly bool   `json:"readOnly"`
	}

	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		Done(w, http.StatusBadRequest, "failed to decode json")
		log.Debug().Msg("failed to parse json")
		return
	}

	log.Debug().Interface("payload", payload).Msg("attempting to create a new folder")

	parentUUID, err := database.StringToNodeID(payload.Parent)

	if err != nil {
		Done(w, http.StatusBadRequest, "invalid parent ID")
		return
	}

	node := &database.NodeTable{
		UserID: 1, // TODO: resolve from auth context once user management is wired up
		Name:   payload.Name,
	}

	err = this.SqliteDb.Transact(r.Context(), func(ctx context.Context, tx sqlx.Queryable) error {

		// root UUID (all zeros) maps to a NULL parent in sqlite
		if parentUUID != database.GetRootID() {

			var parent database.NodeTable

			if err := this.SqliteDb.LoadNodeByUUID(ctx, tx, parentUUID, &parent); err != nil {
				return err
			}

			node.ParentID = &parent.ID
		}

		return this.SqliteDb.EnsureFolder(ctx, tx, node)
	})

	if errors.Is(err, sql.ErrNoRows) {
		Done(w, http.StatusNotFound, "parent folder not found")
		return
	}

	if err != nil {
		Done(w, http.StatusInternalServerError, "failed to create folder")
		return
	}

	WriteJson(w, CreateFolderResponse{FolderID: node.UUID.String()})
}
