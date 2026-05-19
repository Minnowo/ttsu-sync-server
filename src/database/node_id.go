package database

import (
	"fmt"
	"strconv"
)

var (
	ErrFileIDInvalid = fmt.Errorf("The file ID is invalid")
)

const RootNodeID = int64(-1)

func SolveParentID(parentID *int64) int64 {
	if parentID == nil {
		return RootNodeID
	}
	return *parentID
}

func StringToNodeID(str string) (int64, error) {

	// TODO: actually have the str encoded to prevent enumeration

	if str == "root" {
		return RootNodeID, nil
	}

	i, err := strconv.ParseInt(str, 10, 64)

	return i, err
}
