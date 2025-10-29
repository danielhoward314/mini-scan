package postgres

import (
	"context"
	"database/sql"
	"errors"

	"github.com/danielhoward314/mini-scan/pkg/dao"
	"github.com/danielhoward314/mini-scan/pkg/dao/postgres/queries"
)

type scans struct {
	db *sql.DB
}

// NewScans returns a private struct that implements the dao.Scans interface
func NewScans(db *sql.DB) dao.Scans {
	return &scans{db: db}
}

// Upsert inserts or updates a scan row
func (s *scans) Upsert(ctx context.Context, scan *dao.Scan) error {
	if scan == nil {
		return errors.New("invalid scan")
	}
	if scan.Ip == "" {
		return errors.New("invalid scan ip")
	}
	if scan.Service == "" {
		return errors.New("invalid scan service")
	}
	_, err := s.db.ExecContext(
		ctx,
		queries.UpsertScan,
		scan.Ip,
		scan.Port,
		scan.Service,
		scan.Response,
		scan.Timestamp,
	)
	if err != nil {
		return err
	}
	return nil
}
