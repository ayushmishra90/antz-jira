package repository

import "github.com/jackc/pgx/v5"

type PostgresRepository struct {
	conn *pgx.Conn
}

func New(conn *pgx.Conn) Repository {
	return &PostgresRepository{
		conn: conn,
	}
}