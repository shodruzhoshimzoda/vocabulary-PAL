package postgres

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

// PostgreSQL error codes: https://www.postgresql.org/docs/current/errcodes-appendix.html
const (
	codeForeignKeyViolation = "23503" // mean domain does not exist
	codeUniqueViolation     = "23505" // mean  domain elaready exists
)

func hasPgCode(err error, code string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == code
}

func isForeignKeyViolation(err error) bool { return hasPgCode(err, codeForeignKeyViolation) }

func isUniqueViolation(err error) bool { return hasPgCode(err, codeUniqueViolation) }