package api

import (
	"sync"
	"ttsu-server/src/db"
)

type TsuApi struct {
	sync.Mutex
	Db db.TsuDB
}
