package sqlite

import (
	"testing"

	"ttsu-server/src/database"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAddUserKey(t *testing.T) {

	db := setupTestDB(t)
	user := addTestUser(t, db)

	key := &database.UserKeyTable{
		ID:    user.ID,
		Token: []byte("mysecrettoken"),
	}

	err := db.AddUserKey(t.Context(), db.Sqlx(), key)
	require.NoError(t, err)
}

func TestAddUserKey_DuplicateToken(t *testing.T) {

	db := setupTestDB(t)
	user := addTestUser(t, db)

	key := &database.UserKeyTable{
		ID:    user.ID,
		Token: []byte("sametoken"),
	}

	require.NoError(t, db.AddUserKey(t.Context(), db.Sqlx(), key))
	assert.Error(t, db.AddUserKey(t.Context(), db.Sqlx(), key))
}

func TestHasUserKey_True(t *testing.T) {

	db := setupTestDB(t)
	user := addTestUser(t, db)

	token := []byte("validtoken")
	require.NoError(t, db.AddUserKey(t.Context(), db.Sqlx(), &database.UserKeyTable{ID: user.ID, Token: token}))

	ok, err := db.HasUserKey(t.Context(), db.Sqlx(), user.ID, token)
	require.NoError(t, err)
	assert.True(t, ok)
}

func TestHasUserKey_WrongToken(t *testing.T) {

	db := setupTestDB(t)
	user := addTestUser(t, db)

	require.NoError(t, db.AddUserKey(t.Context(), db.Sqlx(), &database.UserKeyTable{ID: user.ID, Token: []byte("realtoken")}))

	ok, err := db.HasUserKey(t.Context(), db.Sqlx(), user.ID, []byte("wrongtoken"))
	require.NoError(t, err)
	assert.False(t, ok)
}

func TestHasUserKey_WrongUser(t *testing.T) {

	db := setupTestDB(t)

	user1 := &database.UserTable{Name: "user1", Password: []byte("pass")}
	user2 := &database.UserTable{Name: "user2", Password: []byte("pass")}
	require.NoError(t, db.AddUser(t.Context(), db.Sqlx(), user1))
	require.NoError(t, db.AddUser(t.Context(), db.Sqlx(), user2))

	token := []byte("sharedtoken")
	require.NoError(t, db.AddUserKey(t.Context(), db.Sqlx(), &database.UserKeyTable{ID: user1.ID, Token: token}))

	ok, err := db.HasUserKey(t.Context(), db.Sqlx(), user2.ID, token)
	require.NoError(t, err)
	assert.False(t, ok)
}

func TestHasUserKey_NoKeys(t *testing.T) {

	db := setupTestDB(t)
	user := addTestUser(t, db)

	ok, err := db.HasUserKey(t.Context(), db.Sqlx(), user.ID, []byte("anytoken"))
	require.NoError(t, err)
	assert.False(t, ok)
}

func TestAddUserKey_MultipleKeysPerUser(t *testing.T) {

	db := setupTestDB(t)
	user := addTestUser(t, db)

	require.NoError(t, db.AddUserKey(t.Context(), db.Sqlx(), &database.UserKeyTable{ID: user.ID, Token: []byte("token1")}))
	require.NoError(t, db.AddUserKey(t.Context(), db.Sqlx(), &database.UserKeyTable{ID: user.ID, Token: []byte("token2")}))

	ok1, err := db.HasUserKey(t.Context(), db.Sqlx(), user.ID, []byte("token1"))
	require.NoError(t, err)
	assert.True(t, ok1)

	ok2, err := db.HasUserKey(t.Context(), db.Sqlx(), user.ID, []byte("token2"))
	require.NoError(t, err)
	assert.True(t, ok2)
}
