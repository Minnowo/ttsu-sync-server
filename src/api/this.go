package api

import (
	"sync"
	"ttsu-server/src/database"
)

type TsuApi struct {
	sync.Mutex
	Db       database.TsuDB
	SqliteDb database.DB
}
