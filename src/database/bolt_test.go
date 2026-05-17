package database

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.etcd.io/bbolt"
)

func setupTestDB(t *testing.T) *TsuDB {

	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")

	bdb, err := bbolt.Open(dbPath, 0600, nil)
	require.NoError(t, err)

	tsu, err := NewTsuDB(bdb)
	require.NoError(t, err)

	t.Cleanup(func() { bdb.Close() })

	return &tsu
}

func TestAddAndReadNode(t *testing.T) {

	db := setupTestDB(t)

	var parent NodeID

	node := &TsuNodeData{
		Name:   "file1",
		Path:   "/file1",
		Parent: parent,
	}

	err := db.AddNode(node)
	require.NoError(t, err)
	assert.NotEqual(t, NodeID{}, node.ID)

	var read TsuNodeData
	err = db.ReadNode(node.ID, &read)
	require.NoError(t, err)

	assert.Equal(t, node.ID, read.ID)
	assert.Equal(t, "file1", read.Name)
	assert.Equal(t, "/file1", read.Path)
}

func TestReadNode_NotFound(t *testing.T) {

	db := setupTestDB(t)

	var id NodeID
	var out TsuNodeData

	err := db.ReadNode(id, &out)
	assert.ErrorIs(t, err, ErrNodeNotFound)
}

func TestWithNode_UpdateNameAndPath(t *testing.T) {
	db := setupTestDB(t)

	node := &TsuNodeData{
		Name: "old",
		Path: "/old",
	}

	require.NoError(t, db.AddNode(node))

	err := db.WithNode(node.ID, func(n *TsuNodeData) error {
		n.Name = "new"
		n.Path = "/new"
		return nil
	})

	require.NoError(t, err)

	var updated TsuNodeData
	require.NoError(t, db.ReadNode(node.ID, &updated))

	assert.Equal(t, "new", updated.Name)
	assert.Equal(t, "/new", updated.Path)
}

func TestWithNode_UpdateFuncError_RollsBack(t *testing.T) {

	db := setupTestDB(t)

	node := &TsuNodeData{
		Name: "original",
		Path: "/original",
	}

	require.NoError(t, db.AddNode(node))

	err := db.WithNode(node.ID, func(n *TsuNodeData) error {
		n.Name = "changed"
		return assert.AnError
	})

	assert.Error(t, err)

	var unchanged TsuNodeData

	require.NoError(t, db.ReadNode(node.ID, &unchanged))
	assert.Equal(t, "original", unchanged.Name)
}

func TestDeleteNode_Recursive(t *testing.T) {

	db := setupTestDB(t)

	root := &TsuNodeData{Name: "root"}
	require.NoError(t, db.AddNode(root))

	child1 := &TsuNodeData{
		Name:   "child1",
		Parent: root.ID,
	}
	require.NoError(t, db.AddNode(child1))

	child2 := &TsuNodeData{
		Name:   "child2",
		Parent: child1.ID,
	}
	require.NoError(t, db.AddNode(child2))

	child3 := &TsuNodeData{
		Name:   "child3",
		Parent: child2.ID,
	}
	require.NoError(t, db.AddNode(child3))

	deleted, err := db.DeleteNode(root.ID)
	require.NoError(t, err)
	assert.Len(t, deleted, 4)

	// check the nodes are deleted
	var check TsuNodeData

	err = db.ReadNode(root.ID, &check)
	assert.ErrorIs(t, err, ErrNodeNotFound)

	err = db.ReadNode(child1.ID, &check)
	assert.ErrorIs(t, err, ErrNodeNotFound)

	err = db.ReadNode(child2.ID, &check)
	assert.ErrorIs(t, err, ErrNodeNotFound)

	err = db.ReadNode(child3.ID, &check)
	assert.ErrorIs(t, err, ErrNodeNotFound)
}

func TestGetChildNodes(t *testing.T) {

	db := setupTestDB(t)

	parent := &TsuNodeData{Name: "parent"}
	require.NoError(t, db.AddNode(parent))

	child1 := &TsuNodeData{
		Name:   "child1",
		Parent: parent.ID,
	}
	child2 := &TsuNodeData{
		Name:   "child2",
		Parent: parent.ID,
	}

	require.NoError(t, db.AddNode(child1))
	require.NoError(t, db.AddNode(child2))

	children, err := db.GetChildNodes(parent.ID)
	require.NoError(t, err)
	assert.Len(t, children, 2)

	names := []string{children[0].Name, children[1].Name}
	assert.Contains(t, names, "child1")
	assert.Contains(t, names, "child2")
}

func TestGetNodeTree(t *testing.T) {

	db := setupTestDB(t)

	root := &TsuNodeData{Name: "root"}
	require.NoError(t, db.AddNode(root))

	child1 := &TsuNodeData{
		Name:   "child1",
		Parent: root.ID,
	}
	require.NoError(t, db.AddNode(child1))

	child2 := &TsuNodeData{
		Name:   "child2",
		Parent: child1.ID,
	}
	require.NoError(t, db.AddNode(child2))

	child3 := &TsuNodeData{
		Name:   "child3",
		Parent: child2.ID,
	}
	require.NoError(t, db.AddNode(child3))

	tree, err := db.GetNodeTree(root.ID)
	require.NoError(t, err)

	require.Equal(t, root.ID, tree.Node.ID)
	require.Equal(t, child1.ID, tree.Children[0].Node.ID)
	require.Equal(t, child2.ID, tree.Children[0].Children[0].Node.ID)
	require.Equal(t, child3.ID, tree.Children[0].Children[0].Children[0].Node.ID)
}
