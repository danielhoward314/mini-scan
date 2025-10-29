-- +goose Up
-- +goose StatementBegin

CREATE TABLE scans (
  id BIGSERIAL PRIMARY KEY,
  ip INET NOT NULL,
  port INTEGER NOT NULL,
  service TEXT NOT NULL,
  response TEXT NOT NULL,
  last_scanned TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX uq_scan_target ON scans (ip, port, service);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS scans;

-- +goose StatementEnd
