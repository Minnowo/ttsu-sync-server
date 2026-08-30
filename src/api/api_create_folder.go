package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"ttsu-server/src/database"

	"github.com/rs/zerolog/log"
	"github.com/vinovest/sqlx"
)

type CreateFolderResponse struct {
	FolderID string `json:"id"`
}

func (this *TsuApi) CreateFolder(w http.ResponseWriter, r *http.Request) {

	userID, ok := UserIDFromContext(r.Context())

	if !ok {
		Unauthorized(w)
		return
	}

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

	parentID, err := database.StringToNodeID(payload.Parent)

	if err != nil {
		Done(w, http.StatusBadRequest, "invalid parent ID")
		return
	}

	node := &database.NodeTable{
		UserID: userID,
		Name:   payload.Name,
	}

	err = this.SqliteDb.Transact(r.Context(), func(ctx context.Context, tx sqlx.Queryable) error {

		log.Info().Int64("parent", parentID).Msg("checking for parent exists")
		// root ID (all zeros) maps to a NULL parent in sqlite
		if parentID != database.RootNodeID {

			var parent database.NodeTable

			if err := this.SqliteDb.LoadNodeByID(ctx, tx, userID, parentID, &parent); err != nil {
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
		log.Error().Err(err).Msg("database error while creating folder")
		Done(w, http.StatusInternalServerError, "failed to create folder")
		return
	}

	WriteJson(w, CreateFolderResponse{FolderID: strconv.FormatInt(node.ID, 10)})
}
