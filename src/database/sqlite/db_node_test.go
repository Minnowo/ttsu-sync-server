package sqlite

import (
	"testing"

	"ttsu-server/src/database"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func addTestUser(t *testing.T, db *SqliteDatabase) *database.UserTable {
	t.Helper()

	user := &database.UserTable{Name: "testuser", Password: []byte("pass")}
	require.NoError(t, db.AddUser(t.Context(), user))

	return user
}

func TestAddNode(t *testing.T) {

	db := setupTestDB(t)
	user := addTestUser(t, db)

	node := &database.NodeTable{
		UserID: user.ID,
		Name:   "file.txt",
		Path:   "./data/ab/abcdef",
	}

	err := db.AddNode(t.Context(), node)
	require.NoError(t, err)

	assert.NotZero(t, node.ID)
	assert.NotEqual(t, database.NodeID{}, node.UUID)
}

func TestAddNode_WithParent(t *testing.T) {

	db := setupTestDB(t)
	user := addTestUser(t, db)

	parent := &database.NodeTable{
		UserID: user.ID,
		Name:   "folder",
	}
	require.NoError(t, db.AddNode(t.Context(), parent))

	child := &database.NodeTable{
		UserID:   user.ID,
		ParentID: &parent.ID,
		Name:     "child.txt",
		Path:     "./data/cd/cdef",
	}

	err := db.AddNode(t.Context(), child)
	require.NoError(t, err)

	assert.NotZero(t, child.ID)
	assert.NotEqual(t, parent.ID, child.ID)
}

func TestAddNode_DuplicateName_SameParent(t *testing.T) {

	db := setupTestDB(t)
	user := addTestUser(t, db)

	node1 := &database.NodeTable{UserID: user.ID, Name: "file.txt"}
	require.NoError(t, db.AddNode(t.Context(), node1))

	node2 := &database.NodeTable{UserID: user.ID, Name: "file.txt"}
	assert.Error(t, db.AddNode(t.Context(), node2))
}

func TestAddNode_UniqueUUID(t *testing.T) {

	db := setupTestDB(t)
	user := addTestUser(t, db)

	node1 := &database.NodeTable{UserID: user.ID, Name: "a"}
	node2 := &database.NodeTable{UserID: user.ID, Name: "b"}

	require.NoError(t, db.AddNode(t.Context(), node1))
	require.NoError(t, db.AddNode(t.Context(), node2))

	assert.NotEqual(t, node1.UUID, node2.UUID)
}
