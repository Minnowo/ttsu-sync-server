package api

import (
	"net/http"
	"sort"
	"ttsu-server/src/database"

	"github.com/gorilla/mux"
	"github.com/rs/zerolog/log"
)

func (this *TsuApi) ListDirectoryFiles(w http.ResponseWriter, r *http.Request) {

	vars := mux.Vars(r)

	folderId, ok := vars["folderId"]

	if !ok {
		Done(w, http.StatusBadRequest, "folder ID must be provided")
		return
	}

	nodeId, err := database.StringToNodeID(folderId)

	if err != nil {
		Done(w, http.StatusBadRequest, "Invalid file ID.")
		return
	}

	children, err := this.Db.GetChildNodes(nodeId)

	switch err {

	case nil:

		sort.Slice(children, func(i, j int) bool {
			return children[i].Name > children[j].Name
		})

		WriteJson(w, children)

	case database.ErrNodeNotFound:
		NotFound(w)

	default:
		log.Error().Err(err).Msg("Unknown error while getting child node metadata.")
		Done(w, http.StatusInternalServerError, "Unknown error while getting child node metadata.")
	}
}
