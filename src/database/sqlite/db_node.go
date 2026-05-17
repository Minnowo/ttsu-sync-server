package sqlite

import (
	"context"

	"ttsu-server/src/database"
)

func (db *SqliteDatabase) AddNode(ctx context.Context, node *database.NodeTable) error {

	node.UUID.GenNew()

	id, err := db.InsertGetLastID(ctx,
		`INSERT INTO TTSU_NODES (USER_ID, PARENT_ID, NAME, PATH, UUID) VALUES (?, ?, ?, ?, ?)`,
		node.UserID, node.ParentID, node.Name, node.Path, node.UUID,
	)

	if err != nil {
		return err
	}

	node.ID = id

	return nil
}
