package sqlite

import (
	"context"
	"ttsu-server/src/database"
)

func (db *SqliteDatabase) AddUser(ctx context.Context, user *database.UserTable) error {

	id, err := db.InsertGetLastID(ctx, `INSERT INTO TTSU_USER (NAME, PASSWORD) VALUES (?, ?)`, user.Name, user.Password)

	if err != nil {
		return err
	}

	user.ID = id

	return nil
}

func (db *SqliteDatabase) LoadUserByID(ctx context.Context, id int64, user *database.UserTable) error {

	return db.GetContext(ctx, user, `SELECT ID, NAME, PASSWORD, CREATED FROM TTSU_USER WHERE ID = ?`, id)
}
