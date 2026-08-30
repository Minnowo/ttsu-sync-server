package sqlite

import (
	"context"
	"fmt"
	"ttsu-server/src/database"

	"github.com/vinovest/sqlx"
)

var sqliteUpMigrations = []database.Migration{
	database.NewMigration(database.VERSION_NONE, 1, migrateNoneTo1),
	database.NewMigration(1, 2, migrate1To2),
	database.NewMigration(2, 3, migrate2To3),
}

func GetMigrationMaxVersion() database.Version {

	last := len(sqliteUpMigrations) - 1

	return sqliteUpMigrations[last].ToVersion
}

func (db *SqliteDatabase) Migrate(ctx context.Context) error {

	version, err := db.GetVersion(ctx)

	if err != nil {

		if SQLiteErrorNoSuchTable.Is(err) {
			version = database.VERSION_NONE
		} else {
			return err
		}
	}

	if version == database.VERSION_UNKNOWN {
		return fmt.Errorf(
			"the database version is unknown, an existing schema exists, but there is no version number: %w",
			database.ErrInvalidDatabaseVersion,
		)
	}

	if version > GetMigrationMaxVersion() {
		return fmt.Errorf(
			"the database version is larger than the maximum migration version: %w",
			database.ErrInvalidDatabaseVersion,
		)
	}

	db.version = version

	newVersion, err := database.RunMigrations(ctx, db, database.Version(version), sqliteUpMigrations)

	// should be used even if an error happens
	db.version = newVersion

	if err != nil {
		return err
	}

	return nil
}

func migrateNoneTo1(ctx context.Context, db database.DB, toVersion database.Version, migrateUp bool) error {

	return db.Transact(ctx, func(ctx context.Context, db sqlx.Queryable) error {

		_, err := db.Exec(`
			-- Migration version tracking
			CREATE TABLE TTSU_VERSION (
				VERSION INTEGER NOT NULL
			);

			CREATE TABLE TTSU_USER (
				ID       INTEGER PRIMARY KEY AUTOINCREMENT NOT NULL,
				NAME     TEXT UNIQUE,
				PASSWORD BLOB,
				CREATED  TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
			);

			-- PARENT_ID references the parent row's ID; If NULL, the item is in the root folder.
			-- Folders have an empty PATH; files have their on-disk path.
			-- PARENT_ID and NAME form a unique key, meaning folders cannot contain 2 files of the same name.
			CREATE TABLE TTSU_NODES (
				ID        INTEGER PRIMARY KEY AUTOINCREMENT NOT NULL,
				USER_ID   INTEGER NOT NULL,
				PARENT_ID INTEGER REFERENCES TTSU_NODES(ID) ON DELETE CASCADE,
				NAME      TEXT    NOT NULL,
				PATH      TEXT    NOT NULL DEFAULT '',

				UNIQUE (USER_ID, PARENT_ID, NAME),
				FOREIGN KEY (USER_ID) REFERENCES TTSU_USER(ID)
			);
			
			CREATE INDEX IDX_TTSU_NODES_PARENT_ID ON TTSU_NODES(PARENT_ID);

			-- need to handle the case for root folder explicitly, since (0, NULL, 'name') is NOT equal to itself.
			CREATE UNIQUE INDEX IDX_TTSU_NODES_UNIQUE_NAME ON TTSU_NODES(USER_ID, NAME) WHERE PARENT_ID IS NULL;
		`)

		if err != nil {
			return err
		}

		_, err = db.Exec(
			`INSERT INTO TTSU_VERSION (VERSION) VALUES (?)`,
			toVersion,
		)

		return err
	})
}

func migrate1To2(ctx context.Context, db database.DB, toVersion database.Version, migrateUp bool) error {

	return db.Transact(ctx, func(ctx context.Context, db sqlx.Queryable) error {

		_, err := db.Exec(`
			-- API keys for reader authentication
			CREATE TABLE TTSU_USER_KEY (
				USER_ID   INTEGER NOT NULL,
				TOKEN     BLOB PRIMARY KEY NOT NULL,
				CREATED   TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
				FOREIGN KEY (USER_ID) REFERENCES TTSU_USER(ID)
			);

			CREATE INDEX IDX_TTSU_USERKEY_ID ON TTSU_USER_KEY(USER_ID, TOKEN);
		`)

		if err != nil {
			return err
		}

		return SetVersion(ctx, db, toVersion)
	})
}

func migrate2To3(ctx context.Context, db database.DB, toVersion database.Version, migrateUp bool) error {

	return db.Transact(ctx, func(ctx context.Context, db sqlx.Queryable) error {

		_, err := db.Exec(`
			ALTER TABLE TTSU_USER_KEY ADD COLUMN NAME TEXT NOT NULL DEFAULT '';

			-- names only need to be unique per user, so keys can be revoked by name
			CREATE UNIQUE INDEX IDX_TTSU_USERKEY_NAME ON TTSU_USER_KEY(USER_ID, NAME);
		`)

		if err != nil {
			return err
		}

		return SetVersion(ctx, db, toVersion)
	})
}
