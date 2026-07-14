package repository

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"ticket-system/internal/models"
)

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func (r *PostgresRepository) CreateUser(email, passwordHash string) (models.User, error) {

	email = normalizeEmail(email)

	var user models.User

	err := r.conn.QueryRow(
		context.Background(),
		`
		INSERT INTO users(email,password_hash)
		VALUES($1,$2)
		RETURNING id,email,password_hash,created_at
		`,
		email,
		passwordHash,
	).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.CreatedAt,
	)

	if err != nil {

		// duplicate email
		if strings.Contains(err.Error(), "duplicate") {
			return models.User{}, ErrUserExists
		}

		return models.User{}, err
	}

	return user, nil
}

func (r *PostgresRepository) GetUserByEmail(email string) (models.User, error) {

	email = normalizeEmail(email)

	var user models.User

	err := r.conn.QueryRow(
		context.Background(),
		`
		SELECT id,email,password_hash,created_at
		FROM users
		WHERE email=$1
		`,
		email,
	).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.CreatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return models.User{}, ErrUserNotFound
	}

	if err != nil {
		return models.User{}, err
	}

	return user, nil
}