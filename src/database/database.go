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
	AddUser(ctx context.Context, tx sqlx.Queryable, user *UserTable) error

	// LoadUserByID loads the user with the given ID into the given struct.
	// Returns an error if there are no rows found.
	LoadUserByID(ctx context.Context, tx sqlx.Queryable, id int64, user *UserTable) error

	// AddNode inserts the given node and updates the reference with the inserted row id.
	// Any ID set on this object will be lost and replaced with an auto increment ID.
	AddNode(ctx context.Context, tx sqlx.Queryable, node *NodeTable) error

	// LoadAllNodes loads all nodes into the given slice, sorted by UserID, ParentID, Name.
	LoadAllNodes(ctx context.Context, tx sqlx.Queryable, nodes *[]NodeTable) error

	// EnsureFolder creates a folder if it does not already exist, then loads
	// the canonical row back into node. Duplicate name under the same parent is not an error.
	EnsureFolder(ctx context.Context, tx sqlx.Queryable, node *NodeTable) error

	// LoadNodeByID loads the node with the given ID into node.
	LoadNodeByID(ctx context.Context, tx sqlx.Queryable, userId, id int64, node *NodeTable) error

	// DeleteNodeByID deletes the node with the given ID and all its descendants.
	// If deleted is non-nil, it is populated with the removed rows so the caller
	// can clean up associated files on disk. Pass nil to skip building the list.
	DeleteNodeByID(ctx context.Context, tx sqlx.Queryable, userId, id int64, deleted *[]NodeTable) error

	// LoadChildNodes loads the direct children of the given parent into nodes,
	// sorted by name descending. Pass nil parentID to list root-level nodes.
	LoadChildNodes(ctx context.Context, tx sqlx.Queryable, userId int64, parentID *int64, nodes *[]NodeTable) error

	// UpdateNode updates the NAME and PATH of the node with the given ID.
	UpdateNode(ctx context.Context, tx sqlx.Queryable, node *NodeTable) error

	// LoadUserByName loads the user with the given name into user.
	// Returns an error if there are no rows found.
	LoadUserByName(ctx context.Context, tx sqlx.Queryable, name string, user *UserTable) error

	// AddUserKey inserts a new named API key for the given user. Fails if the
	// user already has a key with the same name.
	AddUserKey(ctx context.Context, tx sqlx.Queryable, key *UserKeyTable) error

	// HasUserKey reports whether the given token belongs to the given user.
	HasUserKey(ctx context.Context, tx sqlx.Queryable, userID int64, token []byte) (bool, error)

	// ListUserKeys loads a summary (name + created, excluding the token itself)
	// of all API keys belonging to the given user, newest first.
	ListUserKeys(ctx context.Context, tx sqlx.Queryable, userID int64, keys *[]UserKeyInfo) error

	// DeleteUserKeyByName revokes the API key with the given name, scoped to the
	// given user. Returns the number of rows deleted (0 or 1).
	DeleteUserKeyByName(ctx context.Context, tx sqlx.Queryable, userID int64, name string) (int64, error)
}

type SQLxDB struct {
	// Do not embed this, it gives the illusion that you can pass SQLxDB into some of the sqlx functions when you cannot.
	DB *sqlx.DB
}

func (db *SQLxDB) Sqlx() *sqlx.DB {
	return db.DB
}

func (db *SQLxDB) Base() *SQLxDB {
	return db
}

func (db *SQLxDB) Close() error {
	return db.DB.Close()
}

func (db *SQLxDB) Transact(ctx context.Context, txFunc func(context.Context, sqlx.Queryable) error) error {
	// The whole point of this method is that if you don't pass in the db.DB (*sqlx.DB) type,
	// you'll get a nil pointer exception and it's unclear why until you realize this.
	//
	// This method makes using sqlx.TransactContext safe by always calling it properly.
	return sqlx.TransactContext(ctx, db.DB, txFunc)
}

// InsertGetLastID executes an INSERT query on the given queryable and returns the auto-generated row ID.
func InsertGetLastID(ctx context.Context, q sqlx.Queryable, query string, args ...any) (int64, error) {

	result, err := q.ExecContext(ctx, query, args...)

	if err != nil {
		return 0, err
	}

	return result.LastInsertId()
}
