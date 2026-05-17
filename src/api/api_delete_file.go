package api

import (
	"net/http"
	"os"
	"ttsu-server/src/database"

	"github.com/gorilla/mux"
)

func (this *TsuApi) DeletePath(w http.ResponseWriter, r *http.Request) {

	vars := mux.Vars(r)

	idToDelete, ok := vars["id"]

	if !ok {
		Done(w, http.StatusBadRequest, "no ID given")
		return
	}

	nodeId, err := database.StringToNodeID(idToDelete)

	if err != nil {
		Done(w, http.StatusBadRequest, "Invalid ID.")
		return
	}

	if nodes, err := this.Db.DeleteNode(nodeId); err != nil {
		Done(w, http.StatusInternalServerError, "An unknown error happened while trying to delete the node.")
		return
	} else {

		for _, node := range nodes {
			os.Remove(node.Path)
		}
	}

	Ok(w)
}
