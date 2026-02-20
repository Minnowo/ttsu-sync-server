package db

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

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
		return GetRootID(), nil
	}

	var id NodeID

	return id, id.FromString(hexStr)
}
