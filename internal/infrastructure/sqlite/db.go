package sqlite

import (
	"database/sql"
	_ "modernc.org/sqlite"
)

func New(uri string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", uri)
	if err != nil {
		return nil, err
	}

	return db, nil
}
