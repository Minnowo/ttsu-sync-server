package database

import (
	"crypto/rand"
	"database/sql/driver"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

var (
	ErrFileIDInvalid = fmt.Errorf("The file ID is invalid")
)
var (
	rootNodeID = NodeID{}
)

func GetRootID() NodeID {
	return rootNodeID
}

const NodeIDSize = 16
const NodeIDStringSize = NodeIDSize * 2

type NodeID [NodeIDSize]byte

func (id *NodeID) GenNew() {
	rand.Read(id[:])
}

func (id NodeID) String() string {
	return hex.EncodeToString(id[:])
}

func (id NodeID) MarshalJSON() ([]byte, error) {
	return json.Marshal(id.String())
}

func (id *NodeID) UnmarshalJSON(data []byte) error {

	var hexStr string

	if err := json.Unmarshal(data, &hexStr); err != nil {
		return fmt.Errorf("NodeID must be a hex string: %w", err)
	}

	decoded, err := StringToNodeID(hexStr)

	if err != nil {
		return err
	}

	copy(id[:], decoded[:])

	return nil
}

// Value implements driver.Valuer, storing the NodeID as a raw BLOB.
func (id NodeID) Value() (driver.Value, error) {
	return id[:], nil
}

// Scan implements sql.Scanner, reading a raw BLOB into the NodeID.
func (id *NodeID) Scan(src any) error {

	b, ok := src.([]byte)

	if !ok {
		return fmt.Errorf("NodeID: cannot scan type %T", src)
	}

	if len(b) != NodeIDSize {
		return fmt.Errorf("NodeID: expected %d bytes, got %d", NodeIDSize, len(b))
	}

	copy(id[:], b)

	return nil
}

func (id *NodeID) FromString(hexStr string) error {

	if NodeIDStringSize != len(hexStr) {
		return ErrFileIDInvalid
	}

	if n, err := hex.Decode(id[:], []byte(hexStr)); err != nil {
		return fmt.Errorf("invalid hex NodeID: %w", err)
	} else if n != NodeIDSize {
		return ErrFileIDInvalid
	}

	return nil
}

func StringToNodeID(hexStr string) (NodeID, error) {

	if hexStr == "root" {
		return rootNodeID, nil
	}

	var id NodeID

	return id, id.FromString(hexStr)
}
