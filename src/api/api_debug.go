package api

import (
	"net/http"
	"ttsu-server/src/database"
)

func (this *TsuApi) Debug(w http.ResponseWriter, r *http.Request) {

	type DebugNode struct {
		Data     database.TsuNodeData `json:"data"`
		Children []DebugNode          `json:"children,omitempty"`
	}

	tree, err := this.Db.GetNodeTree(database.GetRootID())

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	WriteJson(w, tree)
}
