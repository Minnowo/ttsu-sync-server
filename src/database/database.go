package database

import (
	"context"
	"fmt"
	"strconv"

	"github.com/vinovest/sqlx"
)

var (
	ErrInvalidDatabaseVersion = fmt.Errorf("database version is invalid")
)

type Version int

const (
	VERSION_UNKNOWN Version = -1
	VERSION_NONE    Version = 0
)

func (v Version) String() string {
	return strconv.Itoa(int(v))
}

// DB is interface for accessing and manipulating data in database.
type DB interface {

	// Sqlx returns the underlying *Sqlx.DB
	Sqlx() *sqlx.DB

	// Base returns the base SQLxDB
	Base() *SQLxDB

	// Transact opens a transaction which is rollback if the function returns an error, otherwise is commited.
	Transact(ctx context.Context, txFunc func(context.Context, sqlx.Queryable) error) error

	// Migrate runs migrations for this database
	Migrate(ctx context.Context) error

	// Get the version of this database, used for migration tracking.
	// If an error is returned, the version returned should not be used.
	GetVersion(ctx context.Context) (Version, error)

	// AddUser creates a new user entry in the db with the given name and password.
	// The given ptr value will be updated with the inserted row ID, or an error will be returned.
	AddUser(ctx context.Context, user *UserTable) error

	// LoadUserByID loads the user with the given ID into the given struct.
	// Returns an error if there is no rows found.
	LoadUserByID(ctx context.Context, id int64, user *UserTable) error
}

type SQLxDB struct {
	*sqlx.DB
}

func (db *SQLxDB) Sqlx() *sqlx.DB {
	return db.DB
}

func (db *SQLxDB) Base() *SQLxDB {
	return db
}

func (db *SQLxDB) Transact(ctx context.Context, txFunc func(context.Context, sqlx.Queryable) error) error {
	// The whole point of this method is that if you don't pass in the db.DB (*sqlx.DB) type,
	// you'll get a nil pointer exception and it's unclear why until you realize this.
	//
	// This method makes using sqlx.TransactContext safe by always calling it properly.
	return sqlx.TransactContext(ctx, db.DB, txFunc)
}

// InsertGetLastID executes an INSERT query and returns the auto-generated row ID.
func (db *SQLxDB) InsertGetLastID(ctx context.Context, query string, args ...any) (int64, error) {

	result, err := db.ExecContext(ctx, query, args...)

	if err != nil {
		return 0, err
	}

	return result.LastInsertId()
}
