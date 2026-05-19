package sqlite

import (
	"context"
	"ttsu-server/src/database"

	"github.com/vinovest/sqlx"
)

func (db *SqliteDatabase) AddUser(ctx context.Context, tx sqlx.Queryable, user *database.UserTable) error {

	id, err := database.InsertGetLastID(ctx, tx,
		`INSERT INTO TTSU_USER (NAME, PASSWORD) VALUES (?, ?)`,
		user.Name, user.Password,
	)

	if err != nil {
		return err
	}

	user.ID = id

	return nil
}

func (db *SqliteDatabase) LoadUserByID(ctx context.Context, tx sqlx.Queryable, id int64, user *database.UserTable) error {

	return tx.GetContext(ctx, user,
		`SELECT ID, NAME, PASSWORD, CREATED FROM TTSU_USER WHERE ID = ?`,
		id,
	)
}

func (db *SqliteDatabase) LoadUserByName(ctx context.Context, tx sqlx.Queryable, name string, user *database.UserTable) error {

	return tx.GetContext(ctx, user,
		`SELECT ID, NAME, PASSWORD, CREATED FROM TTSU_USER WHERE NAME = ?`,
		name,
	)
}
