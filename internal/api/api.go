package api

import "github.com/shivanshumangal007-dev/gohook/internal/store"

// Api holds the dependencies used by HTTP handlers.
type Api struct {
	Db store.PostgresStore
}
