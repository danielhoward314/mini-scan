package queries

// UpsertScan inserts a new scan row for unique ip+port+service combos
// or, as long as the update has a newer scan timestamp,
// updates an existing ip+port+service row's `response` and `last_scanned`
const UpsertScan = `
INSERT INTO scans (ip, port, service, response, last_scanned)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (ip, port, service)
DO UPDATE SET
  response = EXCLUDED.response,
  last_scanned = EXCLUDED.last_scanned
WHERE EXCLUDED.last_scanned > scans.last_scanned;
`
