package sqlite

import (
	"context"

	"ttsu-server/src/database"

	"github.com/vinovest/sqlx"
)

func (db *SqliteDatabase) LoadAllNodes(ctx context.Context, tx sqlx.Queryable, nodes *[]database.NodeTable) error {

	return tx.SelectContext(ctx, nodes, `
		SELECT ID, USER_ID, PARENT_ID, NAME, PATH
		FROM TTSU_NODES
		ORDER BY USER_ID, PARENT_ID, ID, NAME
	`)
}

// EnsureFolder inserts a folder if it does not already exist, then loads the
// canonical row (by PARENT_ID + NAME) back into node. A duplicate name under
// the same parent is silently ignored — the existing row is returned instead.
func (db *SqliteDatabase) EnsureFolder(ctx context.Context, tx sqlx.Queryable, node *database.NodeTable) error {

	return sqlx.TransactContext(ctx, tx, func(ctx context.Context, tx sqlx.Queryable) error {

		_, err := tx.ExecContext(ctx,
			`INSERT OR IGNORE INTO TTSU_NODES (USER_ID, PARENT_ID, NAME, PATH) VALUES (?, ?, ?, '')`,
			node.UserID, node.ParentID, node.Name,
		)

		if err != nil {
			return err
		}

		return tx.GetContext(ctx, node,
			`SELECT ID, USER_ID, PARENT_ID, NAME, PATH FROM TTSU_NODES WHERE USER_ID = ? AND PARENT_ID IS ? AND NAME = ?`,
			node.UserID, node.ParentID, node.Name,
		)
	})
}

func (db *SqliteDatabase) LoadNodeByID(ctx context.Context, tx sqlx.Queryable, userID, id int64, node *database.NodeTable) error {

	return tx.GetContext(ctx, node,
		`SELECT ID, USER_ID, PARENT_ID, NAME, PATH FROM TTSU_NODES WHERE USER_ID = ? AND ID = ?`,
		userID, id,
	)
}

func (db *SqliteDatabase) DeleteNodeByID(ctx context.Context, tx sqlx.Queryable, userID, id int64, deleted *[]database.NodeTable) error {

	return sqlx.TransactContext(ctx, tx, func(ctx context.Context, tx sqlx.Queryable) error {

		if deleted != nil {

			err := tx.SelectContext(ctx, deleted, `
			WITH RECURSIVE descendants AS (
				SELECT ID, USER_ID, PARENT_ID, NAME, PATH
				FROM TTSU_NODES WHERE USER_ID = ? AND ID = ?
				UNION ALL
				SELECT n.ID, n.USER_ID, n.PARENT_ID, n.NAME, n.PATH
				FROM TTSU_NODES n INNER JOIN descendants d ON n.PARENT_ID = d.ID AND n.USER_ID = ?
			)
			SELECT ID, USER_ID, PARENT_ID, NAME, PATH FROM descendants
			`, userID, id, userID)

			if err != nil {
				return err
			}
		}

		_, err := tx.ExecContext(ctx,
			`DELETE FROM TTSU_NODES WHERE USER_ID = ? AND ID = ?`,
			userID, id,
		)

		return err
	})
}

func (db *SqliteDatabase) LoadChildNodes(ctx context.Context, tx sqlx.Queryable, userID int64, parentID *int64, nodes *[]database.NodeTable) error {

	return tx.SelectContext(ctx, nodes, `
		SELECT ID, USER_ID, PARENT_ID, NAME, PATH
		FROM TTSU_NODES WHERE USER_ID = ? AND PARENT_ID IS ?
		ORDER BY NAME DESC
	`, userID, parentID)
}

func (db *SqliteDatabase) UpdateNode(ctx context.Context, tx sqlx.Queryable, node *database.NodeTable) error {

	_, err := tx.ExecContext(ctx,
		`UPDATE TTSU_NODES SET NAME = ?, PATH = ? WHERE ID = ?`,
		node.Name, node.Path, node.ID,
	)

	return err
}

func (db *SqliteDatabase) AddNode(ctx context.Context, tx sqlx.Queryable, node *database.NodeTable) error {

	id, err := database.InsertGetLastID(ctx, tx,
		`INSERT INTO TTSU_NODES (USER_ID, PARENT_ID, NAME, PATH) VALUES (?, ?, ?, ?)`,
		node.UserID, node.ParentID, node.Name, node.Path,
	)

	if err != nil {
		return err
	}

	node.ID = id

	return nil
}
