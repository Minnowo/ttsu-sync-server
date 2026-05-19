package sqlite

import (
	"context"

	"ttsu-server/src/database"

	"github.com/vinovest/sqlx"
)

func (db *SqliteDatabase) LoadAllNodes(ctx context.Context, tx sqlx.Queryable, nodes *[]database.NodeTable) error {

	return tx.SelectContext(ctx, nodes, `
		SELECT ID, USER_ID, PARENT_ID, NAME, PATH, UUID
		FROM TTSU_NODES
		ORDER BY USER_ID, PARENT_ID, NAME
	`)
}

// EnsureFolder inserts a folder if it does not already exist, then loads the
// canonical row (by PARENT_ID + NAME) back into node. A duplicate name under
// the same parent is silently ignored — the existing row is returned instead.
func (db *SqliteDatabase) EnsureFolder(ctx context.Context, tx sqlx.Queryable, node *database.NodeTable) error {

	return sqlx.TransactContext(ctx, tx, func(ctx context.Context, tx sqlx.Queryable) error {

		node.UUID.GenNew()

		_, err := tx.ExecContext(ctx,
			`INSERT OR IGNORE INTO TTSU_NODES (USER_ID, PARENT_ID, NAME, PATH, UUID) VALUES (?, ?, ?, '', ?)`,
			node.UserID, node.ParentID, node.Name, node.UUID,
		)

		if err != nil {
			return err
		}

		return tx.GetContext(ctx, node,
			`SELECT ID, USER_ID, PARENT_ID, NAME, PATH, UUID FROM TTSU_NODES WHERE PARENT_ID IS ? AND NAME = ?`,
			node.ParentID, node.Name,
		)
	})
}

func (db *SqliteDatabase) LoadNodeByUUID(ctx context.Context, tx sqlx.Queryable, uuid database.NodeID, node *database.NodeTable) error {

	return tx.GetContext(ctx, node,
		`SELECT ID, USER_ID, PARENT_ID, NAME, PATH, UUID FROM TTSU_NODES WHERE UUID = ?`,
		uuid,
	)
}

func (db *SqliteDatabase) DeleteNodeByUUID(ctx context.Context, tx sqlx.Queryable, uuid database.NodeID, deleted *[]database.NodeTable) error {

	return sqlx.TransactContext(ctx, tx, func(ctx context.Context, tx sqlx.Queryable) error {

		if deleted != nil {

			err := tx.SelectContext(ctx, deleted, `
			WITH RECURSIVE descendants AS (
				SELECT ID, USER_ID, PARENT_ID, NAME, PATH, UUID
				FROM TTSU_NODES WHERE UUID = ?
				UNION ALL
				SELECT n.ID, n.USER_ID, n.PARENT_ID, n.NAME, n.PATH, n.UUID
				FROM TTSU_NODES n INNER JOIN descendants d ON n.PARENT_ID = d.ID
			)
			SELECT ID, USER_ID, PARENT_ID, NAME, PATH, UUID FROM descendants
			`, uuid)

			if err != nil {
				return err
			}
		}

		_, err := tx.ExecContext(ctx,
			`DELETE FROM TTSU_NODES WHERE UUID = ?`,
			uuid,
		)

		return err
	})
}

func (db *SqliteDatabase) LoadChildNodes(ctx context.Context, tx sqlx.Queryable, parentID *int64, nodes *[]database.NodeTable) error {

	return tx.SelectContext(ctx, nodes, `
		SELECT ID, USER_ID, PARENT_ID, NAME, PATH, UUID
		FROM TTSU_NODES WHERE PARENT_ID IS ?
		ORDER BY NAME DESC
	`, parentID)
}

func (db *SqliteDatabase) UpdateNode(ctx context.Context, tx sqlx.Queryable, node *database.NodeTable) error {

	_, err := tx.ExecContext(ctx,
		`UPDATE TTSU_NODES SET NAME = ?, PATH = ? WHERE ID = ?`,
		node.Name, node.Path, node.ID,
	)

	return err
}

func (db *SqliteDatabase) AddNode(ctx context.Context, tx sqlx.Queryable, node *database.NodeTable) error {

	node.UUID.GenNew()

	id, err := database.InsertGetLastID(ctx, tx,
		`INSERT INTO TTSU_NODES (USER_ID, PARENT_ID, NAME, PATH, UUID) VALUES (?, ?, ?, ?, ?)`,
		node.UserID, node.ParentID, node.Name, node.Path, node.UUID,
	)

	if err != nil {
		return err
	}

	node.ID = id

	return nil
}
