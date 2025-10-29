package postgres

import (
	"database/sql"

	"github.com/danielhoward314/mini-scan/pkg/dao"
)

// NewDatastore returns a postgres implementation for the primary datastore
func NewDatastore(db *sql.DB) *dao.Datastore {
	return &dao.Datastore{
		Scans: NewScans(db),
	}
}
