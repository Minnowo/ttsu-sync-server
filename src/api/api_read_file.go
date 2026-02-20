package api

import (
	"net/http"
	"os"
	"ttsu-server/src/db"

	"github.com/gorilla/mux"
	"github.com/rs/zerolog/log"
)

func (this *TsuApi) ReadFileData(w http.ResponseWriter, r *http.Request) {

	vars := mux.Vars(r)

	fileId, ok := vars["fileId"]

	if !ok {
		Done(w, http.StatusBadRequest, "file ID must be provided")
		return
	}

	nodeId, err := db.StringToNodeID(fileId)

	if err != nil {
		Done(w, http.StatusBadRequest, "Invalid file ID.")
		return
	}

	var node db.TsuNodeData

	switch this.Db.ReadNode(nodeId, &node) {

	case nil:

		if data, err := os.ReadFile(node.Path); err != nil {
			Done(w, http.StatusInternalServerError, "Unknown error reading file from disk.")
		} else {
			w.Write(data)
		}

	case db.ErrNodeNotFound:
		NotFound(w)

	default:
		log.Error().Err(err).Msg("Unknown error while reading file metadata.")
		Done(w, http.StatusInternalServerError, "Unknown error while getting file metadata.")
	}
}
