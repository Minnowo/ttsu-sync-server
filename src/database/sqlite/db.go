package sqlite

import (
	"ttsu-server/src/database"
)

type SqliteDatabase struct {
	database.SQLxDB
	version database.Version
}
