package database

import "time"

// VersionTable is the TTSU_VERSION table.
type VersionTable struct {
	Version Version `db:"version"`
}

// UserTable is the TTSU_USER table.
type UserTable struct {
	ID       int64     `db:"id"`
	Name     string    `db:"name"`
	Password []byte    `db:"password"`
	Created  time.Time `db:"created"`
}

// NodeTable is the TTSU_NODES table.
type NodeTable struct {
	ID       int64  `db:"id" json:"id"`
	UserID   int64  `db:"user_id" json:"userId"`
	ParentID *int64 `db:"parent_id" json:"parentId"`
	Name     string `db:"name" json:"name"`
	Path     string `db:"path" json:"path"`
}

// UserKeyTable is the TTSU_USER_KEY table.
type UserKeyTable struct {
	ID      int64     `db:"id"`
	Token   []byte    `db:"token"`
	Name    string    `db:"name"`
	Created time.Time `db:"created"`
}

// UserKeyInfo is a summary of an API key.
type UserKeyInfo struct {
	Name    string    `db:"name" json:"name"`
	Created time.Time `db:"created" json:"created"`
}
