package sqlite

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

type Client struct {
	*sql.DB
}

func New(uri string) (*Client, error) {
	db, err := sql.Open("sqlite", uri)
	if err != nil {
		return nil, err
	}

	return &Client{
		DB: db,
	}, nil
}
