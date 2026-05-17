package api

import (
	"encoding/json"
	"net/http"
	"ttsu-server/src/database"

	"github.com/rs/zerolog/log"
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

	parentId, err := database.StringToNodeID(payload.Parent)

	if err != nil {
		Done(w, http.StatusBadRequest, "Invalid parent ID.")
		return
	}

	var node database.TsuNodeData

	if err := this.Db.ReadNodeByName(parentId, payload.Name, &node); err != nil {

		if err != database.ErrNodeNotFound {
			Done(w, http.StatusInternalServerError, "Unknown error while creating folder node.")
			return
		}

		node.Parent = parentId
		node.Name = payload.Name

		if err := this.Db.AddNode(&node); err != nil {
			Done(w, http.StatusInternalServerError, "Unknown error while creating folder node.")
			return
		}
	}

	WriteJson(w, CreateFolderResponse{
		FolderID: node.ID.String(),
	})
}
