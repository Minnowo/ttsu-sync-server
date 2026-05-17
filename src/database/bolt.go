package database

import (
	"encoding/json"
	"fmt"

	"go.etcd.io/bbolt"
)

var (
	ErrBucketNotFound = fmt.Errorf("Could not get bucket")
	ErrFileIDInvalid  = fmt.Errorf("The file ID is invalid")
	ErrNodeNotFound   = fmt.Errorf("The not was nont found")
	ErrInvalidName    = fmt.Errorf("The file name is invalid")
	errStopIteration  = fmt.Errorf("stop iteration")
)

var (
	MetadataBucket = []byte("metadata")
	ChildrenBucket = []byte("children")

	childrenExistsValue = []byte{255}
	rootNodeID          = NodeID{}
)

const (
	maxDepth = 10_000
)

type TsuDB struct {
	db *bbolt.DB
}

func NewTsuDB(db *bbolt.DB) (TsuDB, error) {

	this := TsuDB{db: db}

	if err := this.EnsureRoot(); err != nil {
		return TsuDB{}, err
	}

	return this, nil
}

func GetRootID() NodeID { return rootNodeID }

func (db *TsuDB) GetDB() *bbolt.DB {
	return db.db
}

// EnsureRoot creates the db buckets and ensures a root node exists.
func (db *TsuDB) EnsureRoot() error {

	return db.db.Update(func(tx *bbolt.Tx) error {

		mBucket, err := tx.CreateBucketIfNotExists(MetadataBucket)

		if err != nil {
			return err
		}

		// root should never have metadata, because it would mean it has a parent.
		if err := mBucket.Delete(rootNodeID[:]); err != nil {
			return err
		}

		cBucket, err := tx.CreateBucketIfNotExists(ChildrenBucket)

		if err != nil {
			return err
		}

		if _, err := cBucket.CreateBucketIfNotExists(rootNodeID[:]); err != nil {
			return err
		}

		return nil
	})
}

// AddNode adds a node in the metadata bucket.
// A new ID is generated and set on the given node.
// All nodes are considered to be 'folders', and can have children.
//
// This function is the only function where nodes can be created.
// This means we know for certain, that nodes cannot exist without a parent node.
// We also know that it is impossible to create a circular reference between a node and its parent (in this method).
func (db *TsuDB) AddNode(node *TsuNodeData) error {

	return db.db.Update(func(tx *bbolt.Tx) error {

		mBucket := tx.Bucket(MetadataBucket)
		cBucket := tx.Bucket(ChildrenBucket)

		if mBucket == nil || cBucket == nil {
			return ErrBucketNotFound
		}

		for {
			node.ID.GenNew()

			// empty node ID is reserved for the root node, which can never exist in the mBucket.
			if node.ID == rootNodeID {
				continue
			}

			if mBucket.Get(node.ID[:]) == nil {
				break
			}
		}

		// store this nodes data
		if data, err := json.Marshal(node); err != nil {
			return err
		} else {
			mBucket.Put(node.ID[:], data)
		}

		// get the parent node
		if folder := cBucket.Bucket(node.Parent[:]); folder == nil {
			return ErrNodeNotFound
		} else {
			folder.Put(node.ID[:], childrenExistsValue)
		}

		// create this node as a parent
		if _, err := cBucket.CreateBucketIfNotExists(node.ID[:]); err != nil {
			return err
		}

		return nil
	})
}

// ReadNode gets a node by its ID.
// If the node does not exist, returns ErrNodeNotFound.
// Otherwise returns the node data.
func (db *TsuDB) ReadNode(key NodeID, outNodeData *TsuNodeData) error {

	return db.db.View(func(tx *bbolt.Tx) error {

		bucket := tx.Bucket(MetadataBucket)

		if bucket == nil {
			return ErrBucketNotFound
		}

		data := bucket.Get(key[:])

		if data == nil {
			return ErrNodeNotFound
		}

		if err := json.Unmarshal(data, &outNodeData); err != nil {
			return err
		}

		return nil
	})
}

func (db *TsuDB) ReadNodeByName(parent NodeID, name string, outNodeData *TsuNodeData) error {

	return db.db.View(func(tx *bbolt.Tx) error {

		mBucket := tx.Bucket(MetadataBucket)
		cBucket := tx.Bucket(ChildrenBucket)

		if mBucket == nil || cBucket == nil {
			return ErrBucketNotFound
		}

		folder := cBucket.Bucket(parent[:])

		if folder == nil {
			return ErrNodeNotFound
		}

		err := folder.ForEach(func(k []byte, v []byte) error {

			var node TsuNodeData

			if data := mBucket.Get(k); data == nil {
				return ErrNodeNotFound
			} else if err := json.Unmarshal(data, &node); err != nil {
				return err
			}

			if node.Name == name {

				*outNodeData = node

				return errStopIteration
			}

			return nil
		})

		if err == nil {
			return ErrNodeNotFound
		}

		if err != errStopIteration {
			return err
		}

		return nil
	})
}

// WithNode provides a reference of the nodes metadata to the given update function.
// If the updateFunc returns an error, the update is canceled and nothing is changed (read only).
// Otherwise the node is updated with the changes made to the node.
// This can only be used to change a nodes name or path.
// Returns ErrNodeNotFound if the node does not exist.
// Returns nil if the node was updated.
func (db *TsuDB) WithNode(key NodeID, updateFunc func(node *TsuNodeData) error) error {

	return db.db.Update(func(tx *bbolt.Tx) error {

		mBucket := tx.Bucket(MetadataBucket)

		if mBucket == nil {
			return ErrBucketNotFound
		}

		var node TsuNodeData

		if data := mBucket.Get(key[:]); data == nil {
			return ErrNodeNotFound
		} else if err := json.Unmarshal(data, &node); err != nil {
			return err
		}

		// node.ID and node.Parent are passed by value, so this is a deep copy
		newNode := node

		if err := updateFunc(&newNode); err != nil {
			return err
		}

		node.Name = newNode.Name
		node.Path = newNode.Path

		data, err := json.Marshal(node)

		if err != nil {
			return err
		}

		mBucket.Put(key[:], data)

		return nil
	})
}

// DeleteNode removes the nodes metadata and children recursively.
// Returns a slice containing the metadata for all deleted nodes.
func (db *TsuDB) DeleteNode(key NodeID) ([]TsuNodeData, error) {

	var deletedNodes []TsuNodeData

	return deletedNodes, db.db.Update(func(tx *bbolt.Tx) error {

		mBucket := tx.Bucket(MetadataBucket)
		cBucket := tx.Bucket(ChildrenBucket)

		if mBucket == nil || cBucket == nil {
			return ErrBucketNotFound
		}

		var recursiveDelete func(nodeIdToDelete NodeID) error

		recursiveDelete = func(nodeIdToDelete NodeID) error {

			var node TsuNodeData

			if data := mBucket.Get(nodeIdToDelete[:]); data != nil {

				if err := json.Unmarshal(data, &node); err != nil {
					return err
				}

				if err := mBucket.Delete(nodeIdToDelete[:]); err != nil {
					return err
				}

				if parent := cBucket.Bucket(node.Parent[:]); parent != nil {
					if err := parent.Delete(nodeIdToDelete[:]); err != nil {
						return err
					}
				}

				deletedNodes = append(deletedNodes, node)
			}

			thisFolder := cBucket.Bucket(nodeIdToDelete[:])

			if thisFolder == nil {
				return nil
			}

			children := make([]NodeID, thisFolder.Stats().KeyN)
			i := 0

			err := thisFolder.ForEach(func(k []byte, v []byte) error {

				copy(children[i][:], k)
				i++

				return nil
			})

			if err != nil {
				return err
			}

			if err := cBucket.DeleteBucket(nodeIdToDelete[:]); err != nil {
				return err
			}

			for i := range children {
				recursiveDelete(children[i])
			}

			return nil
		}

		return recursiveDelete(key)
	})
}

// GetChildNodes returns a slice of all direct children of the given node (not recursive).
func (db *TsuDB) GetChildNodes(parent NodeID) ([]TsuNodeData, error) {

	var files []TsuNodeData

	err := db.db.View(func(tx *bbolt.Tx) error {

		mBucket := tx.Bucket(MetadataBucket)
		cBucket := tx.Bucket(ChildrenBucket)

		if mBucket == nil || cBucket == nil {
			return ErrBucketNotFound
		}

		fBucket := cBucket.Bucket(parent[:])

		if fBucket == nil {
			return ErrNodeNotFound
		}

		files = make([]TsuNodeData, fBucket.Stats().KeyN)
		i := 0

		return fBucket.ForEach(func(k []byte, v []byte) error {

			data := mBucket.Get(k)

			if err := json.Unmarshal(data, &files[i]); err != nil {
				return err
			}

			i++

			return nil
		})
	})

	if err != nil {
		return nil, err
	}

	return files, nil
}

// GetNodeTree gets a the node and all its children in a tree structure.
func (db *TsuDB) GetNodeTree(key NodeID) (TsuNodeTree, error) {

	var tree TsuNodeTree

	return tree, db.db.Update(func(tx *bbolt.Tx) error {

		mBucket := tx.Bucket(MetadataBucket)
		cBucket := tx.Bucket(ChildrenBucket)

		if mBucket == nil || cBucket == nil {
			return ErrBucketNotFound
		}

		var recursiveGet func(node NodeID, parentNode *TsuNodeTree) error

		recursiveGet = func(nodeID NodeID, nodeTree *TsuNodeTree) error {

			if data := mBucket.Get(nodeID[:]); data == nil {

				if nodeID != rootNodeID {
					return ErrNodeNotFound
				}

				nodeTree.Node = TsuNodeData{
					Name: "root",
					Path: "/",
				}

			} else if err := json.Unmarshal(data, &nodeTree.Node); err != nil {
				return err
			}

			thisFolder := cBucket.Bucket(nodeID[:])

			if thisFolder == nil {
				return nil
			}

			nodeTree.Children = make([]TsuNodeTree, thisFolder.Stats().KeyN)
			i := 0

			err := thisFolder.ForEach(func(k []byte, v []byte) error {

				copy(nodeTree.Children[i].Node.ID[:], k)
				i++

				return nil
			})

			if err != nil {
				return err
			}

			for i := range nodeTree.Children {

				err := recursiveGet(nodeTree.Children[i].Node.ID, &nodeTree.Children[i])

				if err != nil {
					return err
				}
			}

			return nil
		}

		return recursiveGet(key, &tree)
	})
}
