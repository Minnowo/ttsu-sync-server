package api

import (
	"sync"
	"ttsu-server/src/database"
)

type TsuApi struct {
	sync.Mutex
	SqliteDb database.DB
}
