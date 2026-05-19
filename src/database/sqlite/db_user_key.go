package sqlite

import (
	"context"

	"ttsu-server/src/database"

	"github.com/vinovest/sqlx"
)

func (db *SqliteDatabase) AddUserKey(ctx context.Context, tx sqlx.Queryable, key *database.UserKeyTable) error {

	_, err := tx.ExecContext(ctx,
		`INSERT INTO TTSU_USER_KEY (USER_ID, TOKEN) VALUES (?, ?)`,
		key.ID, key.Token,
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
