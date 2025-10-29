package queries

// UpsertScan inserts or updates a scan row
const UpsertScan = `
INSERT INTO scans (ip, port, service, last_seen)
VALUES ($1, $2, $3, now())
ON CONFLICT (ip, port, service)
DO UPDATE SET
  last_seen = EXCLUDED.last_seen;`
