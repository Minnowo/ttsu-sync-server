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
	require.NoError(t, db.AddUser(t.Context(), db.Sqlx(), user))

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

	err := db.AddNode(t.Context(), db.Sqlx(), node)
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
	require.NoError(t, db.AddNode(t.Context(), db.Sqlx(), parent))

	child := &database.NodeTable{
		UserID:   user.ID,
		ParentID: &parent.ID,
		Name:     "child.txt",
		Path:     "./data/cd/cdef",
	}

	err := db.AddNode(t.Context(), db.Sqlx(), child)
	require.NoError(t, err)

	assert.NotZero(t, child.ID)
	assert.NotEqual(t, parent.ID, child.ID)
}

func TestAddNode_DuplicateName_SameParent(t *testing.T) {

	db := setupTestDB(t)
	user := addTestUser(t, db)

	node1 := &database.NodeTable{UserID: user.ID, Name: "file.txt"}
	require.NoError(t, db.AddNode(t.Context(), db.Sqlx(), node1))

	node2 := &database.NodeTable{UserID: user.ID, Name: "file.txt"}
	assert.Error(t, db.AddNode(t.Context(), db.Sqlx(), node2))
}

func TestAddNode_UniqueUUID(t *testing.T) {

	db := setupTestDB(t)
	user := addTestUser(t, db)

	node1 := &database.NodeTable{UserID: user.ID, Name: "a"}
	node2 := &database.NodeTable{UserID: user.ID, Name: "b"}

	require.NoError(t, db.AddNode(t.Context(), db.Sqlx(), node1))
	require.NoError(t, db.AddNode(t.Context(), db.Sqlx(), node2))

	assert.NotEqual(t, node1.UUID, node2.UUID)
}

func TestEnsureFolder_CreatesFolder(t *testing.T) {

	db := setupTestDB(t)
	user := addTestUser(t, db)

	node := &database.NodeTable{UserID: user.ID, Name: "documents"}

	err := db.EnsureFolder(t.Context(), db.Sqlx(), node)
	require.NoError(t, err)

	assert.NotZero(t, node.ID)
	assert.NotEqual(t, database.NodeID{}, node.UUID)
	assert.Equal(t, "documents", node.Name)
}

func TestEnsureFolder_IdempotentOnDuplicateName(t *testing.T) {

	db := setupTestDB(t)
	user := addTestUser(t, db)

	node1 := &database.NodeTable{UserID: user.ID, Name: "documents"}
	require.NoError(t, db.EnsureFolder(t.Context(), db.Sqlx(), node1))

	node2 := &database.NodeTable{UserID: user.ID, Name: "documents"}
	err := db.EnsureFolder(t.Context(), db.Sqlx(), node2)
	require.NoError(t, err)

	assert.Equal(t, node1.ID, node2.ID)
	assert.Equal(t, node1.UUID, node2.UUID)
}

func TestEnsureFolder_WithParent(t *testing.T) {

	db := setupTestDB(t)
	user := addTestUser(t, db)

	parent := &database.NodeTable{UserID: user.ID, Name: "parent"}
	require.NoError(t, db.EnsureFolder(t.Context(), db.Sqlx(), parent))

	child := &database.NodeTable{UserID: user.ID, ParentID: &parent.ID, Name: "child"}
	err := db.EnsureFolder(t.Context(), db.Sqlx(), child)
	require.NoError(t, err)

	assert.NotZero(t, child.ID)
	assert.NotEqual(t, parent.ID, child.ID)
}

func TestEnsureFolder_SameNameDifferentParent(t *testing.T) {

	db := setupTestDB(t)
	user := addTestUser(t, db)

	parent1 := &database.NodeTable{UserID: user.ID, Name: "parent1"}
	parent2 := &database.NodeTable{UserID: user.ID, Name: "parent2"}
	require.NoError(t, db.EnsureFolder(t.Context(), db.Sqlx(), parent1))
	require.NoError(t, db.EnsureFolder(t.Context(), db.Sqlx(), parent2))

	child1 := &database.NodeTable{UserID: user.ID, ParentID: &parent1.ID, Name: "shared"}
	child2 := &database.NodeTable{UserID: user.ID, ParentID: &parent2.ID, Name: "shared"}

	require.NoError(t, db.EnsureFolder(t.Context(), db.Sqlx(), child1))
	require.NoError(t, db.EnsureFolder(t.Context(), db.Sqlx(), child2))

	assert.NotEqual(t, child1.ID, child2.ID)
}

func TestLoadNodeByUUID(t *testing.T) {

	db := setupTestDB(t)
	user := addTestUser(t, db)

	node := &database.NodeTable{UserID: user.ID, Name: "folder"}
	require.NoError(t, db.EnsureFolder(t.Context(), db.Sqlx(), node))

	loaded := &database.NodeTable{}
	err := db.LoadNodeByUUID(t.Context(), db.Sqlx(), node.UUID, loaded)
	require.NoError(t, err)

	assert.Equal(t, node.ID, loaded.ID)
	assert.Equal(t, node.UUID, loaded.UUID)
	assert.Equal(t, "folder", loaded.Name)
}

func TestLoadNodeByUUID_NotFound(t *testing.T) {

	db := setupTestDB(t)

	var uuid database.NodeID
	uuid.GenNew()

	err := db.LoadNodeByUUID(t.Context(), db.Sqlx(), uuid, &database.NodeTable{})
	assert.Error(t, err)
}

func TestDeleteNodeByUUID(t *testing.T) {

	db := setupTestDB(t)
	user := addTestUser(t, db)

	node := &database.NodeTable{UserID: user.ID, Name: "folder"}
	require.NoError(t, db.EnsureFolder(t.Context(), db.Sqlx(), node))

	err := db.DeleteNodeByUUID(t.Context(), db.Sqlx(), node.UUID, nil)
	require.NoError(t, err)

	err = db.LoadNodeByUUID(t.Context(), db.Sqlx(), node.UUID, &database.NodeTable{})
	assert.Error(t, err, "node should no longer exist after deletion")
}

func TestDeleteNodeByUUID_PopulatesDeletedSlice(t *testing.T) {

	db := setupTestDB(t)
	user := addTestUser(t, db)

	node := &database.NodeTable{UserID: user.ID, Name: "docs", Path: "./data/ab/abc123"}
	require.NoError(t, db.AddNode(t.Context(), db.Sqlx(), node))

	var deleted []database.NodeTable
	err := db.DeleteNodeByUUID(t.Context(), db.Sqlx(), node.UUID, &deleted)
	require.NoError(t, err)

	require.Len(t, deleted, 1)
	assert.Equal(t, node.UUID, deleted[0].UUID)
	assert.Equal(t, node.Name, deleted[0].Name)
	assert.Equal(t, node.Path, deleted[0].Path)
}

func TestDeleteNodeByUUID_NilDeletedSlice(t *testing.T) {

	db := setupTestDB(t)
	user := addTestUser(t, db)

	node := &database.NodeTable{UserID: user.ID, Name: "folder"}
	require.NoError(t, db.EnsureFolder(t.Context(), db.Sqlx(), node))

	err := db.DeleteNodeByUUID(t.Context(), db.Sqlx(), node.UUID, nil)
	require.NoError(t, err)
}

func TestDeleteNodeByUUID_NotFound(t *testing.T) {

	db := setupTestDB(t)

	var uuid database.NodeID
	uuid.GenNew()

	err := db.DeleteNodeByUUID(t.Context(), db.Sqlx(), uuid, nil)
	assert.NoError(t, err)
}

func TestDeleteNodeByUUID_WithChildren_PopulatesAllDescendants(t *testing.T) {

	db := setupTestDB(t)
	user := addTestUser(t, db)

	parent := &database.NodeTable{UserID: user.ID, Name: "parent"}
	require.NoError(t, db.EnsureFolder(t.Context(), db.Sqlx(), parent))

	child1 := &database.NodeTable{UserID: user.ID, ParentID: &parent.ID, Name: "child1", Path: "./data/aa/aaa"}
	child2 := &database.NodeTable{UserID: user.ID, ParentID: &parent.ID, Name: "child2", Path: "./data/bb/bbb"}
	require.NoError(t, db.AddNode(t.Context(), db.Sqlx(), child1))
	require.NoError(t, db.AddNode(t.Context(), db.Sqlx(), child2))

	var deleted []database.NodeTable
	err := db.DeleteNodeByUUID(t.Context(), db.Sqlx(), parent.UUID, &deleted)
	require.NoError(t, err)

	assert.Len(t, deleted, 3)

	var names []string
	for _, n := range deleted {
		names = append(names, n.Name)
	}
	assert.Contains(t, names, "parent")
	assert.Contains(t, names, "child1")
	assert.Contains(t, names, "child2")
}

func TestLoadChildNodes_RootLevel(t *testing.T) {

	db := setupTestDB(t)
	user := addTestUser(t, db)

	a := &database.NodeTable{UserID: user.ID, Name: "a"}
	b := &database.NodeTable{UserID: user.ID, Name: "b"}
	require.NoError(t, db.EnsureFolder(t.Context(), db.Sqlx(), a))
	require.NoError(t, db.EnsureFolder(t.Context(), db.Sqlx(), b))

	var children []database.NodeTable
	err := db.LoadChildNodes(t.Context(), db.Sqlx(), nil, &children)
	require.NoError(t, err)

	require.Len(t, children, 2)
	assert.Equal(t, "b", children[0].Name)
	assert.Equal(t, "a", children[1].Name)
}

func TestLoadChildNodes_WithParent(t *testing.T) {

	db := setupTestDB(t)
	user := addTestUser(t, db)

	parent := &database.NodeTable{UserID: user.ID, Name: "parent"}
	require.NoError(t, db.EnsureFolder(t.Context(), db.Sqlx(), parent))

	child1 := &database.NodeTable{UserID: user.ID, ParentID: &parent.ID, Name: "child1"}
	child2 := &database.NodeTable{UserID: user.ID, ParentID: &parent.ID, Name: "child2"}
	require.NoError(t, db.EnsureFolder(t.Context(), db.Sqlx(), child1))
	require.NoError(t, db.EnsureFolder(t.Context(), db.Sqlx(), child2))

	var children []database.NodeTable
	err := db.LoadChildNodes(t.Context(), db.Sqlx(), &parent.ID, &children)
	require.NoError(t, err)

	require.Len(t, children, 2)
	assert.Equal(t, "child2", children[0].Name)
	assert.Equal(t, "child1", children[1].Name)
}

func TestLoadChildNodes_DoesNotReturnGrandchildren(t *testing.T) {

	db := setupTestDB(t)
	user := addTestUser(t, db)

	parent := &database.NodeTable{UserID: user.ID, Name: "parent"}
	require.NoError(t, db.EnsureFolder(t.Context(), db.Sqlx(), parent))

	child := &database.NodeTable{UserID: user.ID, ParentID: &parent.ID, Name: "child"}
	require.NoError(t, db.EnsureFolder(t.Context(), db.Sqlx(), child))

	grandchild := &database.NodeTable{UserID: user.ID, ParentID: &child.ID, Name: "grandchild"}
	require.NoError(t, db.EnsureFolder(t.Context(), db.Sqlx(), grandchild))

	var children []database.NodeTable
	err := db.LoadChildNodes(t.Context(), db.Sqlx(), &parent.ID, &children)
	require.NoError(t, err)

	require.Len(t, children, 1)
	assert.Equal(t, "child", children[0].Name)
}

func TestLoadChildNodes_EmptyFolder(t *testing.T) {

	db := setupTestDB(t)
	user := addTestUser(t, db)

	parent := &database.NodeTable{UserID: user.ID, Name: "empty"}
	require.NoError(t, db.EnsureFolder(t.Context(), db.Sqlx(), parent))

	var children []database.NodeTable
	err := db.LoadChildNodes(t.Context(), db.Sqlx(), &parent.ID, &children)
	require.NoError(t, err)

	assert.Empty(t, children)
}

func TestUpdateNode_Name(t *testing.T) {

	db := setupTestDB(t)
	user := addTestUser(t, db)

	node := &database.NodeTable{UserID: user.ID, Name: "original"}
	require.NoError(t, db.EnsureFolder(t.Context(), db.Sqlx(), node))

	node.Name = "updated"
	err := db.UpdateNode(t.Context(), db.Sqlx(), node)
	require.NoError(t, err)

	var loaded database.NodeTable
	require.NoError(t, db.LoadNodeByUUID(t.Context(), db.Sqlx(), node.UUID, &loaded))
	assert.Equal(t, "updated", loaded.Name)
}

func TestUpdateNode_Path(t *testing.T) {

	db := setupTestDB(t)
	user := addTestUser(t, db)

	node := &database.NodeTable{UserID: user.ID, Name: "file.txt", Path: "./data/aa/old"}
	require.NoError(t, db.AddNode(t.Context(), db.Sqlx(), node))

	node.Path = "./data/bb/new"
	err := db.UpdateNode(t.Context(), db.Sqlx(), node)
	require.NoError(t, err)

	var loaded database.NodeTable
	require.NoError(t, db.LoadNodeByUUID(t.Context(), db.Sqlx(), node.UUID, &loaded))
	assert.Equal(t, "./data/bb/new", loaded.Path)
}

func TestUpdateNode_DoesNotAffectOtherNodes(t *testing.T) {

	db := setupTestDB(t)
	user := addTestUser(t, db)

	a := &database.NodeTable{UserID: user.ID, Name: "a"}
	b := &database.NodeTable{UserID: user.ID, Name: "b"}
	require.NoError(t, db.EnsureFolder(t.Context(), db.Sqlx(), a))
	require.NoError(t, db.EnsureFolder(t.Context(), db.Sqlx(), b))

	a.Name = "a-renamed"
	require.NoError(t, db.UpdateNode(t.Context(), db.Sqlx(), a))

	var loadedB database.NodeTable
	require.NoError(t, db.LoadNodeByUUID(t.Context(), db.Sqlx(), b.UUID, &loadedB))
	assert.Equal(t, "b", loadedB.Name)
}

func TestLoadAllNodes_SortOrder(t *testing.T) {

	db := setupTestDB(t)

	user1 := &database.UserTable{Name: "user1", Password: []byte("pass")}
	user2 := &database.UserTable{Name: "user2", Password: []byte("pass")}
	require.NoError(t, db.AddUser(t.Context(), db.Sqlx(), user1))
	require.NoError(t, db.AddUser(t.Context(), db.Sqlx(), user2))

	b := &database.NodeTable{UserID: user1.ID, Name: "b"}
	a := &database.NodeTable{UserID: user1.ID, Name: "a"}
	c := &database.NodeTable{UserID: user2.ID, Name: "c"}

	require.NoError(t, db.EnsureFolder(t.Context(), db.Sqlx(), b))
	require.NoError(t, db.EnsureFolder(t.Context(), db.Sqlx(), a))
	require.NoError(t, db.EnsureFolder(t.Context(), db.Sqlx(), c))

	var nodes []database.NodeTable
	require.NoError(t, db.LoadAllNodes(t.Context(), db.Sqlx(), &nodes))

	require.Len(t, nodes, 3)
	assert.Equal(t, user1.ID, nodes[0].UserID)
	assert.Equal(t, "a", nodes[0].Name)
	assert.Equal(t, user1.ID, nodes[1].UserID)
	assert.Equal(t, "b", nodes[1].Name)
	assert.Equal(t, user2.ID, nodes[2].UserID)
	assert.Equal(t, "c", nodes[2].Name)
}
