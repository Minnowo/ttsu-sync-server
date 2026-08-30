package sqlite

import (
	"context"

	"ttsu-server/src/database"

	"github.com/vinovest/sqlx"
)

func (db *SqliteDatabase) AddUserKey(ctx context.Context, tx sqlx.Queryable, key *database.UserKeyTable) error {

	_, err := tx.ExecContext(ctx,
		`INSERT INTO TTSU_USER_KEY (USER_ID, TOKEN, NAME) VALUES (?, ?, ?)`,
		key.ID, key.Token, key.Name,
	)

	return err
}

func (db *SqliteDatabase) HasUserKey(ctx context.Context, tx sqlx.Queryable, userID int64, token []byte) (bool, error) {

	var count int

	err := tx.GetContext(ctx, &count,
		`SELECT COUNT(*) FROM TTSU_USER_KEY WHERE USER_ID = ? AND TOKEN = ?`,
		userID, token,
	)

	return count > 0, err
}

func (db *SqliteDatabase) ListUserKeys(ctx context.Context, tx sqlx.Queryable, userID int64, keys *[]database.UserKeyInfo) error {

	return tx.SelectContext(ctx, keys,
		`SELECT NAME AS name, CREATED AS created FROM TTSU_USER_KEY WHERE USER_ID = ? ORDER BY CREATED DESC`,
		userID,
	)
}

func (db *SqliteDatabase) DeleteUserKeyByName(ctx context.Context, tx sqlx.Queryable, userID int64, name string) (int64, error) {

	result, err := tx.ExecContext(ctx,
		`DELETE FROM TTSU_USER_KEY WHERE USER_ID = ? AND NAME = ?`,
		userID, name,
	)

	if err != nil {
		return 0, err
	}

	return result.RowsAffected()
}
