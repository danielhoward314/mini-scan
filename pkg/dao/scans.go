package dao

import (
	"context"
	"time"
)

// Scan is database representation of a single scan result
type Scan struct {
	Ip        string
	Port      uint32
	Service   string
	Timestamp time.Time
	Response  string
}

// Scans is the interface for operations on the `scans` table
type Scans interface {
	Upsert(ctx context.Context, scan *Scan) error
}
