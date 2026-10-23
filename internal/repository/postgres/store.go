// Package postgres implements persistence using database/sql and PostgreSQL.
package postgres

import "database/sql"

type Store struct{ DB *sql.DB }
