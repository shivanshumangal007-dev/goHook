package api

import (
	"github.com/shivanshumangal007-dev/gohook/internal/store"
)

type Api struct {
	Db *store.PostgresStore
}
