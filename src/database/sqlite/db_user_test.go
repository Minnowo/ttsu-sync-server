package sqlite

import (
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

	"ttsu-server/src/database"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestDB(t *testing.T) *SqliteDatabase {
	t.Helper()

	ctx := t.Context()

	db, err := OpenSqliteDatabase(ctx, filepath.Join(t.TempDir(), "test.db"))
	require.NoError(t, err)
	require.NoError(t, db.Migrate(ctx))

	t.Cleanup(func() { db.Close() })

	return db
}

func TestAddUser(t *testing.T) {

	db := setupTestDB(t)
	ctx := t.Context()

	user := &database.UserTable{
		Name:     "alice",
		Password: []byte("secret"),
	}

	err := db.AddUser(ctx, user)
	require.NoError(t, err)
	assert.NotZero(t, user.ID)
}

func TestAddUser_DuplicateName(t *testing.T) {

	db := setupTestDB(t)
	ctx := t.Context()

	user1 := &database.UserTable{Name: "alice", Password: []byte("secret")}
	require.NoError(t, db.AddUser(ctx, user1))

	user2 := &database.UserTable{Name: "alice", Password: []byte("other")}
	assert.Error(t, db.AddUser(ctx, user2))
}

func TestLoadUserByID(t *testing.T) {

	db := setupTestDB(t)
	ctx := t.Context()

	user := &database.UserTable{
		Name:     "bob",
		Password: []byte("hunter2"),
	}
	require.NoError(t, db.AddUser(ctx, user))

	loaded := &database.UserTable{}
	err := db.LoadUserByID(ctx, user.ID, loaded)
	require.NoError(t, err)

	assert.Equal(t, user.ID, loaded.ID)
	assert.Equal(t, "bob", loaded.Name)
	assert.Equal(t, []byte("hunter2"), loaded.Password)
	assert.NotZero(t, loaded.Created)
}

func TestLoadUserByID_NotFound(t *testing.T) {

	db := setupTestDB(t)
	ctx := t.Context()

	user := &database.UserTable{}
	err := db.LoadUserByID(ctx, 99999, user)
	assert.True(t, errors.Is(err, sql.ErrNoRows))
}
