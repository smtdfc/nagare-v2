package models

import (
	"time"

	"github.com/uptrace/bun"
)

type SessionType int

const (
	UserSession   SessionType = 0
	PluginSession SessionType = 1
)

type Session struct {
	bun.BaseModel `bun:"table:sessions,alias:s"`

	ID    string `bun:",pk,type:uuid"`
	Title string `bun:",notnull"`

	Type     SessionType `bun:",default:0"`
	PluginID string      `bun:",nullzero,type:uuid"`

	CreatedAt time.Time `bun:",nullzero,notnull,default:current_timestamp"`
	UpdatedAt time.Time `bun:",nullzero,notnull,default:current_timestamp"`
}
