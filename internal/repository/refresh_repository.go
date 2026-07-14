package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"ticket-system/internal/models"
)

func (r *PostgresRepository) SaveRefreshToken(userID int, token string, expiry time.Time) error {

	_, err := r.conn.Exec(
		context.Background(),
		`
		INSERT INTO refresh_tokens(user_id, token, expiry)
		VALUES($1,$2,$3)
		`,
		userID,
		token,
		expiry,
	)

	return err
}

func (r *PostgresRepository) GetRefresh(token string) (models.RefreshToken, error) {

	var refresh models.RefreshToken

	err := r.conn.QueryRow(
		context.Background(),
		`
		SELECT user_id, token, expiry
		FROM refresh_tokens
		WHERE token=$1
		`,
		token,
	).Scan(
		&refresh.UserID,
		&refresh.Token,
		&refresh.Expiry,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return models.RefreshToken{}, ErrTokenNotFound
	}

	if err != nil {
		return models.RefreshToken{}, err
	}

	return refresh, nil
}

func (r *PostgresRepository) DeleteRefreshToken(token string) error {

	commandTag, err := r.conn.Exec(
		context.Background(),
		`
		DELETE FROM refresh_tokens
		WHERE token=$1
		`,
		token,
	)

	if err != nil {
		return err
	}

	if commandTag.RowsAffected() == 0 {
		return ErrTokenNotFound
	}

	return nil
}