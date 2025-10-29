package postgres_test

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/danielhoward314/mini-scan/pkg/dao"
	"github.com/danielhoward314/mini-scan/pkg/dao/postgres"
	"github.com/danielhoward314/mini-scan/pkg/dao/postgres/queries"
)

var _ = Describe("Scans.Upsert", func() {
	var (
		db       *sql.DB
		mock     sqlmock.Sqlmock
		scansDAO dao.Scans
		ctx      context.Context
	)

	BeforeEach(func() {
		var err error
		db, mock, err = sqlmock.New()
		Expect(err).ToNot(HaveOccurred())
		scansDAO = postgres.NewScans(db)
		ctx = context.Background()
	})

	AfterEach(func() {
		db.Close()
	})

	It("inserts a new scan row", func() {
		now := time.Now()
		mock.ExpectExec(regexp.QuoteMeta(queries.UpsertScan)).
			WithArgs("1.1.1.1", uint32(80), "HTTP", "response", now).
			WillReturnResult(sqlmock.NewResult(1, 1))

		err := scansDAO.Upsert(ctx, &dao.Scan{
			Ip:        "1.1.1.1",
			Port:      80,
			Service:   "HTTP",
			Response:  "response",
			Timestamp: now,
		})
		Expect(err).ToNot(HaveOccurred())
		Expect(mock.ExpectationsWereMet()).To(Succeed())
	})

	It("returns error when scan is nil", func() {
		err := scansDAO.Upsert(ctx, nil)
		Expect(err).To(MatchError("invalid scan"))
	})

	It("returns error when IP is missing", func() {
		err := scansDAO.Upsert(ctx, &dao.Scan{
			Service:  "HTTP",
			Response: "response",
		})
		Expect(err).To(MatchError("invalid scan ip"))
	})

	It("returns error when Service is missing", func() {
		err := scansDAO.Upsert(ctx, &dao.Scan{
			Ip:       "1.1.1.1",
			Response: "response",
		})
		Expect(err).To(MatchError("invalid scan service"))
	})

	It("returns error when ExecContext fails", func() {
		now := time.Now()
		mock.ExpectExec(regexp.QuoteMeta(queries.UpsertScan)).
			WithArgs("1.1.1.1", uint32(80), "HTTP", "response", now).
			WillReturnError(errors.New("db error"))

		err := scansDAO.Upsert(ctx, &dao.Scan{
			Ip:        "1.1.1.1",
			Port:      80,
			Service:   "HTTP",
			Response:  "response",
			Timestamp: now,
		})
		Expect(err).To(MatchError("db error"))
	})
})
