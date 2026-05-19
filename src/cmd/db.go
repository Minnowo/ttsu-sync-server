package cmd

import (
	"context"
	"ttsu-server/src/database/sqlite"
)

func openDB(ctx context.Context) (*sqlite.SqliteDatabase, error) {

	db, err := sqlite.OpenSqliteDatabase(ctx, "metadata.sqlite")
	if err != nil {
		return nil, err
	}

	if err := db.Migrate(ctx); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}
