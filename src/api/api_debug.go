package api

import (
	"fmt"
	"net/http"
	"strings"
	"ttsu-server/src/database"
)

func (this *TsuApi) Debug(w http.ResponseWriter, r *http.Request) {

	var nodes []database.NodeTable

	if err := this.SqliteDb.LoadAllNodes(r.Context(), this.SqliteDb.Sqlx(), &nodes); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")

	fmt.Fprintf(w, "%-8s  %-8s  %-10s  %-64s  %s\n", "USER_ID", "ID", "PARENT_ID", "NAME", "PATH")
	fmt.Fprintf(w, "%s\n", strings.Repeat("-", 96))

	for _, node := range nodes {
		parentID := "-"
		if node.ParentID != nil {
			parentID = fmt.Sprintf("%d", *node.ParentID)
		}
		fmt.Fprintf(w, "%-8d  %-8d  %-10s  %-64s  %s\n", node.UserID, node.ID, parentID, node.Name, node.Path)
	}
}
